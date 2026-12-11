package engine

// Quest kinds drive which action advances the active bounty.
const (
	QuestKill  = "kill"
	QuestGold  = "gold"
	QuestItems = "items"
)

// Quest is a repeatable bounty. Targets and rewards scale with how many the
// player has already completed.
type Quest struct {
	ID          string
	Name        string
	Description string
	Kind        string

	TargetBase    int
	TargetPerTier int
	RewardGold    int
	RewardGoldPer int
	RewardXP      int
	RewardXPPer   int
}

// Quests rotate in order as they are completed.
var Quests = []Quest{
	{
		ID: "vermintide", Name: "Vermintide",
		Description: "Defeat creatures in the wild.",
		Kind:        QuestKill,
		TargetBase:  5, TargetPerTier: 2,
		RewardGold: 15, RewardGoldPer: 5, RewardXP: 20, RewardXPPer: 10,
	},
	{
		ID: "full_coffer", Name: "Full Coffer",
		Description: "Earn gold by any means.",
		Kind:        QuestGold,
		TargetBase:  50, TargetPerTier: 25,
		RewardGold: 10, RewardGoldPer: 5, RewardXP: 15, RewardXPPer: 8,
	},
	{
		ID: "trophy_hunter", Name: "Trophy Hunter",
		Description: "Collect items from the world or the shop.",
		Kind:        QuestItems,
		TargetBase:  4, TargetPerTier: 1,
		RewardGold: 20, RewardGoldPer: 6, RewardXP: 10, RewardXPPer: 6,
	},
}

// ActiveQuest returns the current bounty, progress and target.
func ActiveQuest(state *State) (Quest, int, int) {
	completed := max(0, state.Meta.QuestsCompleted)
	q := Quests[completed%len(Quests)]
	target := q.TargetBase + q.TargetPerTier*completed
	return q, state.Meta.QuestProgress, target
}

// AdvanceQuest records progress for the active bounty and resolves it.
func AdvanceQuest(state *State, kind string, amount int) Events {
	if amount <= 0 {
		return nil
	}

	q, progress, target := ActiveQuest(state)
	if q.Kind != kind {
		return nil
	}

	progress += amount
	state.Meta.QuestProgress = progress
	if progress < target {
		return nil
	}

	completed := state.Meta.QuestsCompleted
	gold := q.RewardGold + q.RewardGoldPer*completed
	xp := q.RewardXP + q.RewardXPPer*completed

	state.Meta.QuestsCompleted++
	state.Meta.QuestProgress = 0
	state.Player.Gold += gold

	events := make(Events, 0, 3)
	events = append(events,
		QuestCompleted{QuestID: q.ID, Name: q.Name, RewardGold: gold, RewardXP: xp},
		GoldGained{Amount: gold},
	)
	events = append(events, GrantXP(state, xp)...)
	return events
}

// GainGold awards gold and advances gold bounties.
func GainGold(state *State, amount int) Events {
	if amount <= 0 {
		return nil
	}
	state.Player.Gold += amount
	events := make(Events, 0, 2)
	events = append(events, GoldGained{Amount: amount})
	events = append(events, AdvanceQuest(state, QuestGold, amount)...)
	return events
}

// GainItem adds an item and advances collection bounties.
func GainItem(state *State, itemID string, qty int) Events {
	if qty <= 0 {
		return nil
	}
	AddItem(&state.Player, itemID, qty)
	events := make(Events, 0, 2)
	events = append(events, ItemAdded{ItemID: NormalizeItemID(itemID), Count: qty})
	events = append(events, AdvanceQuest(state, QuestItems, qty)...)
	return events
}
