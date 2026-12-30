// Package ruletest groups the rules by the part of a document they are
// about, for tests that ask what kalka says of one part.
package ruletest

import (
	"slices"
	"strings"

	. "github.com/golbinski/kalka/internal/rules"
)

var parts = map[string][]string{
	"file":      {FrontmatterNotClosed, FormatUnknown, KalkaIDInvalid, OwnerMissing, OwnerInvalid, ParentInvalid, DomainNameInvalid, DomainNameReserved, DomainVersionInvalid, DomainKeyOnBlueprint, IssueInvalid, IssuePluginUnknown, ArchiveTimeInvalid, ImplementedTimeInvalid, NotPublished},
	"log":       {FileUnreadable, BodyNotClosed, SecondReviewLog, LogTextUnparsed, EntryEdited, EntryRepeated, EntryTooLarge, EntryNotClosed, EntryHeadingLevel, CommentOnRemoved, CommentOnEarlierVersion},
	"block":     {ForeignFormat, TabInBlock, WrongIndentation, CommentInBlock, WordAfterKind, BlockEmpty, UnknownKeyword, KeywordNotLowercase, ColonAfterKeyword, KeywordMisplaced, KeywordRepeated, HeaderIncomplete, AttributeWithoutItem, ValueMissing, ValueNotAllowed, NameInvalid, ReferenceWithSpaces, NameUsedTwice},
	"trace":     {RefInvalid, TraceWithoutHeading, StepBeforeLane, NoSteps, LaneEmpty, LaneNameInvalid, TooManyLanes, ManySteps, TooManySteps, TextTooLong, NameUsedTwice, NamesDifferInCase, UnknownStep, ChangesUnknownTerm, ReferenceRepeated, EdgeAcrossLanes, NextToItself, NextCycle, BackGoesForward, LaneDisconnected, NextUnlabelled, BackUnlabelled, ConditionTextRepeated, ConditionWithoutText, ConditionRequiredAndEnsured, ConditionEndedAndEnsured, RealizesNotAbove, RealizesRedundant, StepWithoutWhy},
	"glossary":  {TooManyItems, TextTooLong, TermTooLong, WordUsedTwice, UnknownTerm, AliasUsed, AliasInNewVersion},
	"invariant": {TooManyItems, TextTooLong, UnknownInvariant, InvariantUnguarded, InvariantGoneInNewer},
	"plan":      {UnknownGoal, ParentReferenceWithoutParent, InheritedItemRedefined, RealizesNotAGoal, GoalCycle, GoalUnclaimed, ParentNotFound, ParentCycle, TwoParents, StoryNamesDomains, PlansNotHere},
	"domain":    {RefInDomain, DomainNeedsTeam, WordAmbiguous, TermRedefined, TermRepeated, TermSharedBySiblings, ParentCycle, SubdomainNameMismatch, AncestorVersionsDiffer, DomainNotHere, ParentDomainNewer},
	"for":       {ForMisplaced, RetiresWithoutFor, ForInDomain, RetiresUnknownItem, ForOffPath, ForItemEffect, ProposalOpen, ProposalDeclined, AdoptedUnreleased, AdoptedReleased},
	"reference": {RefUnresolved, RefStale, DomainNotHere, DomainNewer, DomainMoved},
}

// In reports whether the rule is about one of the parts, named in one text:
// "plan domain".
func In(names, rule string) bool {
	return slices.ContainsFunc(strings.Fields(names), func(n string) bool {
		rs, ok := parts[n]
		if !ok {
			panic("ruletest: no part " + n)
		}
		return slices.Contains(rs, rule)
	})
}
