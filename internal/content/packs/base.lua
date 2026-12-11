-- Base content pack for Grimoire.
-- Add-only: every ID here must be new. Set allow_override = true to replace.
return {
	statuses = {
		chill = {
			name = "Chill",
			kind = "debuff",
			max_stacks = 2,
			attack_mod = -0.10,
		},
	},

	skills = {
		shadowstep = {
			name = "Shadowstep",
			description = "Active: a swift cut that can inflict bleed.",
			kind = "active",
			branch = "Blade",
			tier = 3,
			point_cost = 1,
			cost = 2,
			cooldown = 2,
			max_rank = 3,
			mastery_max = 3,
			requires = { "power_strike" },
			effects = {
				{ kind = "damage", power = 1.1 },
				{ kind = "status", target = "enemy", status = "bleed", turns = 2, chance = 0.75 },
			},
		},
		chilling_touch = {
			name = "Chilling Touch",
			description = "Active: light damage that can chill the target.",
			kind = "active",
			branch = "Arcana",
			tier = 1,
			point_cost = 1,
			cost = 1,
			cooldown = 2,
			max_rank = 3,
			mastery_max = 3,
			effects = {
				{ kind = "damage", power = 0.6 },
				{ kind = "status", target = "enemy", status = "chill", turns = 2, chance = 1.0 },
			},
		},
	},

	items = {
		moonpetal = {
			name = "Moonpetal",
			hp_min = 8,
			hp_max = 8,
			price = 10,
		},
	},

	enemies = {
		wisp = {
			name = "Wisp",
			hp = 9,
			attack_min = 2,
			attack_max = 3,
			xp = 6,
			gold = 3,
			weight = 12,
			loot = {
				{ item = "moonpetal", chance = 0.40 },
			},
		},
	},

	locations = {
		moonlit_grove = {
			name = "Moonlit Grove",
			description = "Silver leaves and drifting lights.",
			min_level = 2,
			enemies = { "wisp", "wolf" },
		},
	},

	quests = {
		{
			id = "moonlight",
			name = "Moonlight",
			description = "Gather moonpetals.",
			kind = "items",
			target_base = 3,
			target_per_tier = 1,
			reward_gold = 12,
			reward_gold_per = 4,
			reward_xp = 12,
			reward_xp_per = 5,
		},
	},
}
