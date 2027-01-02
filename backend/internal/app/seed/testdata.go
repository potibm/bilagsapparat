package seed

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"

	"github.com/potibm/bilagsapparat/internal/app/domain"
	store "github.com/potibm/bilagsapparat/internal/app/store/gorm"
)

// ErrNotEmpty means the database already has events; test data is only generated into an empty instance.
var ErrNotEmpty = errors.New("database already contains events")

// ErrNoMasterData means there are no budget items to build budgets from (seed the template first).
var ErrNoMasterData = errors.New("no budget items: seed the master data template first")

const (
	defaultTestDataSeed = 1
	centsPerUnit        = 100
	minBaseAmount       = 25.0   // units (e.g. €)
	maxBaseAmount       = 2500.0 // units
	fallbackShare       = 0.3    // misc items are smaller
	yearlyIncrease      = 1.04
	minNoise            = 0.85
	maxNoise            = 1.2
	roundTo             = 500 // minor units: amounts end in 0 or 5 units
	recurringChance     = 85  // % of recurring items an event uses
	oneOffChance        = 30  // % of non-recurring items an event uses
	closingDoneChance   = 70  // % of items already complete in the event being closed
	planningIncrease    = 1.05
	testMembers         = 6
	paypalChance        = 40
	germanBBANDigits    = 18
	partyMonth          = time.August
	partyWeekOfMonth    = 2
	daysPerWeek         = 7
	partyLengthDays     = 2
)

// TestDataOptions configure the generator.
type TestDataOptions struct {
	PartyName string
	// Now decides which years the events get (the current one is in planning).
	Now time.Time
	// Seed makes the data reproducible; 0 means the default seed.
	Seed uint64
}

// TestDataSummary reports what was generated.
type TestDataSummary struct {
	Events           int
	EventBudgetItems int
	Users            int
}

type testEvent struct {
	yearsAgo int
	status   string
}

// Five editions with a gap (as real parties have): two locked, a skipped year, one locked, one closing,
// and the current one in planning.
var testEvents = []testEvent{
	{5, store.EventStatusLocked},
	{4, store.EventStatusLocked},
	{2, store.EventStatusLocked},
	{1, store.EventStatusClosing},
	{0, store.EventStatusPlanning},
}

// TestData fills an empty instance with realistic data to try things out: past events with budgets that grow
// over the years, an event being closed, one in planning, and users with payout details.
func TestData(ctx context.Context, db *store.Store, opts TestDataOptions) (TestDataSummary, error) {
	var summary TestDataSummary

	count, err := db.CountEvents(ctx)
	if err != nil {
		return summary, err
	}

	if count > 0 {
		return summary, ErrNotEmpty
	}

	items, err := db.AllBudgetItems(ctx)
	if err != nil {
		return summary, err
	}

	if len(items) == 0 {
		return summary, ErrNoMasterData
	}

	seed := opts.Seed
	if seed == 0 {
		seed = defaultTestDataSeed
	}

	faker := gofakeit.New(seed)
	gen := generator{db: db, faker: faker, opts: opts, items: items, base: baseAmounts(faker, items)}

	for index, plan := range testEvents {
		created, err := gen.createTestEvent(ctx, plan, index)
		if err != nil {
			return summary, err
		}

		summary.Events++
		summary.EventBudgetItems += created
	}

	if err := activateNewest(ctx, db); err != nil {
		return summary, err
	}

	users, err := createTestUsers(ctx, db, faker, opts.Now)
	if err != nil {
		return summary, err
	}

	summary.Users = users

	return summary, nil
}

// activateNewest marks the event in planning, as an organizer would once the previous one is over.
func activateNewest(ctx context.Context, db *store.Store) error {
	events, _, err := db.ListEvents(ctx, store.ListQuery{Sort: "year", Order: "DESC", End: 1})
	if err != nil {
		return err
	}

	if len(events) == 0 {
		return nil
	}

	if _, err := db.ActivateEvent(ctx, events[0].ID); err != nil {
		return fmt.Errorf("activating event %d: %w", events[0].Year, err)
	}

	return nil
}

// baseAmounts gives every budget item a typical size, spread log-uniformly: many small items, few big ones.
func baseAmounts(faker *gofakeit.Faker, items []store.MasterBudgetItem) map[int64]float64 {
	base := make(map[int64]float64, len(items))

	for _, item := range items {
		amount := math.Exp(faker.Float64Range(math.Log(minBaseAmount), math.Log(maxBaseAmount)))
		if item.IsFallback {
			amount *= fallbackShare
		}

		base[item.ID] = amount
	}

	return base
}

// generator holds what all events are generated from.
type generator struct {
	db    *store.Store
	faker *gofakeit.Faker
	opts  TestDataOptions
	items []store.MasterBudgetItem
	base  map[int64]float64
}

func (g generator) createTestEvent(ctx context.Context, plan testEvent, index int) (int, error) {
	year := g.opts.Now.Year() - plan.yearsAgo
	startsAt, endsAt := partyWeekend(year)

	event := store.Event{
		Name:     strings.TrimSpace(g.opts.PartyName + " " + strconv.Itoa(year)),
		Year:     year,
		StartsAt: &startsAt,
		EndsAt:   &endsAt,
		Status:   plan.status,
	}
	if err := g.db.CreateEvent(ctx, &event); err != nil {
		return 0, fmt.Errorf("creating event %d: %w", year, err)
	}

	growth := math.Pow(yearlyIncrease, float64(index))
	created := 0

	for _, item := range g.items {
		if !usesItem(g.faker, item, plan) {
			continue
		}

		amount := g.base[item.ID] * growth * g.faker.Float64Range(minNoise, maxNoise)
		complete := false

		switch plan.status {
		case store.EventStatusPlanning:
			amount *= planningIncrease
		case store.EventStatusClosing:
			complete = chance(g.faker) <= closingDoneChance
		default:
			complete = true
		}

		if _, _, err := g.db.SetEventBudgetForecast(ctx, event.ID, item.ID, roundAmount(amount), complete); err != nil {
			return 0, fmt.Errorf("budget of %s: %w", event.Name, err)
		}

		created++
	}

	return created, nil
}

func usesItem(faker *gofakeit.Faker, item store.MasterBudgetItem, plan testEvent) bool {
	switch {
	case item.IsFallback:
		return true
	case item.Recurring && plan.status == store.EventStatusPlanning:
		return true
	case item.Recurring:
		return chance(faker) <= recurringChance
	default:
		return chance(faker) <= oneOffChance
	}
}

const percent = 100

// chance returns a random percentage (1–100) to compare against the *Chance constants.
func chance(faker *gofakeit.Faker) int {
	return faker.Number(1, percent)
}

// roundAmount turns units into minor units, rounded to 5 units like real quotes.
func roundAmount(units float64) int64 {
	cents := units * centsPerUnit

	return int64(math.Round(cents/roundTo)) * roundTo
}

// partyWeekend returns Friday and Sunday of the second weekend in August.
func partyWeekend(year int) (startsAt, endsAt string) {
	first := time.Date(year, partyMonth, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(time.Friday) - int(first.Weekday()) + daysPerWeek) % daysPerWeek
	friday := first.AddDate(0, 0, offset+(partyWeekOfMonth-1)*daysPerWeek)

	return friday.Format(time.DateOnly), friday.AddDate(0, 0, partyLengthDays).Format(time.DateOnly)
}

func createTestUsers(ctx context.Context, db *store.Store, faker *gofakeit.Faker, now time.Time) (int, error) {
	people := []store.UserIdentity{
		{Subject: "testdata-admin", Name: "Ada Admin", Email: "ada.admin@example.org", IsAdmin: true},
	}

	for i := range testMembers {
		first, last := faker.FirstName(), faker.LastName()
		people = append(people, store.UserIdentity{
			Subject: "testdata-member-" + strconv.Itoa(i+1),
			Name:    first + " " + last,
			Email:   strings.ToLower(first+"."+last) + "@example.org",
		})
	}

	for _, person := range people {
		if _, err := db.UpsertUser(ctx, person, now); err != nil {
			return 0, fmt.Errorf("creating user %s: %w", person.Name, err)
		}

		iban := domain.IBANWithCheckDigits("DE", faker.DigitN(germanBBANDigits))

		paypal := ""
		if chance(faker) <= paypalChance {
			paypal = person.Email
		}

		if _, err := db.UpdatePayout(ctx, person.Subject, iban, person.Name, paypal); err != nil {
			return 0, fmt.Errorf("payout details of %s: %w", person.Name, err)
		}
	}

	return len(people), nil
}
