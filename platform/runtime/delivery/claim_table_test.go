package delivery_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
)

var (
	claimA = delivery.ClaimKey{Kind: 1, ID: 1}
	claimB = delivery.ClaimKey{Kind: 2, ID: 6}
	claimC = delivery.ClaimKey{Kind: 2, ID: 7}
)

func TestAConnectionHoldsOneClaimOfEachKind(t *testing.T) {
	table := delivery.NewClaimTable()
	if _, err := table.Take(1, []delivery.ClaimKey{claimA, claimB}); err != nil {
		t.Fatal(err)
	}
	if holder, ok := table.Holder(claimB); !ok || holder != 1 {
		t.Fatalf("the holder is %v, %v; want 1", holder, ok)
	}
	_, err := table.Take(1, []delivery.ClaimKey{claimC})
	if !errors.Is(err, delivery.ErrClaimKindHeld) {
		t.Fatalf("a second claim of a kind was given: %v", err)
	}
	_, err = table.Take(3, []delivery.ClaimKey{claimC, {Kind: 2, ID: 8}})
	if !errors.Is(err, delivery.ErrClaimKindHeld) {
		t.Fatalf("two claims of a kind in one call were given: %v", err)
	}
}

func TestATakeTakesTheClaimsFromWhoHoldsThemAndReturnsThoseThatLostOne(t *testing.T) {
	table := delivery.NewClaimTable()
	table.Take(1, []delivery.ClaimKey{claimA})
	table.Take(2, []delivery.ClaimKey{claimB})

	lost, err := table.Take(3, []delivery.ClaimKey{claimA, claimB})

	if err != nil || !slices.Equal(lost, []delivery.ConnectionID{1, 2}) {
		t.Fatalf("the connections that lost a claim are %v, %v; want 1 and 2", lost, err)
	}
	if holder, _ := table.Holder(claimA); holder != 3 {
		t.Fatalf("the holder of the claim A is %d, want 3", holder)
	}
	if len(table.ClaimsOf(1)) != 0 || len(table.ClaimsOf(2)) != 0 {
		t.Fatalf("the connections 1 and 2 hold %v and %v", table.ClaimsOf(1), table.ClaimsOf(2))
	}
}

func TestATakeThatLeavesAConnectionItsOtherClaims(t *testing.T) {
	table := delivery.NewClaimTable()
	table.Take(1, []delivery.ClaimKey{claimA, claimB})

	lost, _ := table.Take(2, []delivery.ClaimKey{claimB})

	if !slices.Equal(lost, []delivery.ConnectionID{1}) {
		t.Fatalf("the connections that lost a claim are %v, want 1", lost)
	}
	if got := table.ClaimsOf(1); !slices.Equal(got, []delivery.ClaimKey{claimA}) {
		t.Fatalf("the connection 1 holds %v, want the claim A", got)
	}
}

func TestATakeThatFailsChangesNothing(t *testing.T) {
	table := delivery.NewClaimTable()
	table.Take(1, []delivery.ClaimKey{claimA, claimB})
	table.Take(2, []delivery.ClaimKey{claimC})

	lost, err := table.Take(2, []delivery.ClaimKey{claimA, {Kind: 3, ID: 1}, claimB})

	if !errors.Is(err, delivery.ErrClaimKindHeld) || len(lost) != 0 {
		t.Fatalf("the take gave %v, %v; want an error and no connection", lost, err)
	}
	if holder, _ := table.Holder(claimA); holder != 1 {
		t.Fatalf("the holder of the claim A is %d, want 1", holder)
	}
	if got := table.ClaimsOf(2); !slices.Equal(got, []delivery.ClaimKey{claimC}) {
		t.Fatalf("the connection 2 holds %v, want the claim C", got)
	}
}

func TestReleaseFreesEveryClaimOfTheConnectionAndReturnsThemInOrder(t *testing.T) {
	table := delivery.NewClaimTable()
	if _, err := table.Take(1, []delivery.ClaimKey{claimA, claimB}); err != nil {
		t.Fatal(err)
	}
	if got := table.Release(1); !slices.Equal(got, []delivery.ClaimKey{claimA, claimB}) {
		t.Fatalf("released %v", got)
	}
	if _, ok := table.Holder(claimB); ok {
		t.Fatal("a claim is still held after the release")
	}
	if _, err := table.Take(2, []delivery.ClaimKey{claimB}); err != nil {
		t.Fatalf("a free claim was not given: %v", err)
	}
}
