package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"
)

const (
	Spades   = "Spades"
	Hearts   = "Hearts"
	Diamonds = "Diamonds"
	Clubs    = "Clubs"
)

type HandRank int

const (
	HighCard HandRank = iota
	OnePair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
	RoyalFlush
)

func (r HandRank) String() string {
	return []string{
		"High Card", "One Pair", "Two Pair", "Three of a Kind",
		"Straight", "Flush", "Full House", "Four of a Kind",
		"Straight Flush", "Royal Flush",
	}[r]
}

type Card struct {
	Suit  string // Spades, Hearts, Diamonds, Clubs
	Value int    // 2-10, J=11, Q=12, K=13, A=14
}

func (c Card) String() string {
	valStr := ""
	switch c.Value {
	case 11:
		valStr = "J"
	case 12:
		valStr = "Q"
	case 13:
		valStr = "K"
	case 14:
		valStr = "A"
	default:
		valStr = fmt.Sprintf("%d", c.Value)
	}
	return fmt.Sprintf("[%s %s]", valStr, c.Suit)
}

type Player struct {
	Name     string
	Hand     []Card
	Rank     HandRank
	TieValue []int
}

func createDeck() []Card {
	suits := []string{Spades, Hearts, Diamonds, Clubs}
	deck := make([]Card, 0, 52)
	for _, suit := range suits {
		for val := 2; val <= 14; val++ {
			deck = append(deck, Card{Suit: suit, Value: val})
		}
	}
	return deck
}

func shuffleDeck(deck []Card) {
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
}

func evaluateHand(hand []Card) (HandRank, []int) {
	sort.Slice(hand, func(i, j int) bool {
		return hand[i].Value > hand[j].Value
	})

	isFlush := true
	for i := 1; i < 5; i++ {
		if hand[i].Suit != hand[0].Suit {
			isFlush = false
			break
		}
	}

	isStraight := false
	if hand[0].Value-hand[4].Value == 4 &&
		hand[0].Value == hand[1].Value+1 &&
		hand[1].Value == hand[2].Value+1 &&
		hand[2].Value == hand[3].Value+1 &&
		hand[3].Value == hand[4].Value+1 {
		isStraight = true
	} else if hand[0].Value == 14 && hand[1].Value == 5 && hand[2].Value == 4 && hand[3].Value == 3 && hand[4].Value == 2 {
		isStraight = true
		hand = append(hand[1:], hand[0])
	}

	counts := make(map[int]int)
	for _, card := range hand {
		counts[card.Value]++
	}

	type countGroup struct {
		val int
		cnt int
	}
	var groups []countGroup
	for k, v := range counts {
		groups = append(groups, countGroup{k, v})
	}

	sort.Slice(groups, func(i, j int) bool {
		if groups[i].cnt != groups[j].cnt {
			return groups[i].cnt > groups[j].cnt
		}
		return groups[i].val > groups[j].val
	})

	var tieValue []int
	for _, g := range groups {
		for i := 0; i < g.cnt; i++ {
			tieValue = append(tieValue, g.val)
		}
	}

	if isFlush && isStraight {
		if tieValue[0] == 14 && tieValue[4] == 10 {
			return RoyalFlush, tieValue
		}
		return StraightFlush, tieValue
	}
	if groups[0].cnt == 4 {
		return FourOfAKind, tieValue
	}
	if groups[0].cnt == 3 && groups[1].cnt == 2 {
		return FullHouse, tieValue
	}
	if isFlush {
		return Flush, tieValue
	}
	if isStraight {
		return Straight, tieValue
	}
	if groups[0].cnt == 3 {
		return ThreeOfAKind, tieValue
	}
	if groups[0].cnt == 2 && groups[1].cnt == 2 {
		return TwoPair, tieValue
	}
	if groups[0].cnt == 2 {
		return OnePair, tieValue
	}

	return HighCard, tieValue
}

func determineWinners(players []Player) []Player {
	if len(players) == 0 {
		return nil
	}

	sort.Slice(players, func(i, j int) bool {
		if players[i].Rank != players[j].Rank {
			return players[i].Rank > players[j].Rank
		}
		for k := 0; k < len(players[i].TieValue); k++ {
			if players[i].TieValue[k] != players[j].TieValue[k] {
				return players[i].TieValue[k] > players[j].TieValue[k]
			}
		}
		return false // เสมอกันทุกใบ
	})

	winners := []Player{players[0]}
	for i := 1; i < len(players); i++ {
		if players[i].Rank == players[0].Rank {
			isEqual := true
			for k := 0; k < len(players[i].TieValue); k++ {
				if players[i].TieValue[k] != players[0].TieValue[k] {
					isEqual = false
					break
				}
			}
			if isEqual {
				winners = append(winners, players[i])
			} else {
				break
			}
		} else {
			break
		}
	}
	return winners
}

func main() {
	deck := createDeck()
	shuffleDeck(deck)

	numPlayers := 4
	cardsPerPlayer := 5
	players := make([]Player, numPlayers)

	for i := 0; i < numPlayers; i++ {
		players[i] = Player{Name: fmt.Sprintf("Player %d", i+1)}
		players[i].Hand = make([]Card, cardsPerPlayer)
		for j := 0; j < cardsPerPlayer; j++ {
			cardIndex := i*cardsPerPlayer + j
			players[i].Hand[j] = deck[cardIndex]
		}
		players[i].Rank, players[i].TieValue = evaluateHand(players[i].Hand)
	}
	cardsLeft := len(deck) - (numPlayers * cardsPerPlayer)

	for _, p := range players {
		var cardStrings []string
		for _, card := range p.Hand {
			cardStrings = append(cardStrings, card.String())
		}
		fmt.Printf("%s: %s -> %s\n", p.Name, strings.Join(cardStrings, " "), p.Rank.String())
	}

	fmt.Printf("\nCards left in deck: %d\n\n", cardsLeft)

	winners := determineWinners(players)

	if len(winners) == 1 {
		fmt.Printf("*** Winner is %s with %s! ***\n", winners[0].Name, winners[0].Rank.String())
	} else {
		var winnerNames []string
		for _, w := range winners {
			winnerNames = append(winnerNames, w.Name)
		}
		fmt.Printf("*** Tie Game! Winners are %s with %s! ***\n", strings.Join(winnerNames, ", "), winners[0].Rank.String())
	}
}
