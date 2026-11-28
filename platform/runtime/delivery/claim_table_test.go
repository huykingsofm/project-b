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

func TestAClaimHasOneConnectionAndAConnectionOneClaimOfEachKind(t *testing.T) {
	table := delivery.NewClaimTable()
	if err := table.Attach(1, []delivery.ClaimKey{claimA, claimB}); err != nil {
		t.Fatal(err)
	}
	if holder, ok := table.Holder(claimB); !ok || holder != 1 {
		t.Fatalf("the holder is %v, %v; want 1", holder, ok)
	}
	err := table.Attach(2, []delivery.ClaimKey{claimB})
	if !errors.Is(err, delivery.ErrClaimHeld) {
		t.Fatalf("a claim held by another was given: %v", err)
	}
	err = table.Attach(1, []delivery.ClaimKey{claimC})
	if !errors.Is(err, delivery.ErrClaimKindHeld) {
		t.Fatalf("a second claim of a kind was given: %v", err)
	}
	err = table.Attach(3, []delivery.ClaimKey{claimC, {Kind: 2, ID: 8}})
	if !errors.Is(err, delivery.ErrClaimKindHeld) {
		t.Fatalf("two claims of a kind in one call were given: %v", err)
	}
}

func TestAnAttachThatFailsGivesNothing(t *testing.T) {
	table := delivery.NewClaimTable()
	if err := table.Attach(1, []delivery.ClaimKey{claimB}); err != nil {
		t.Fatal(err)
	}
	if err := table.Attach(2, []delivery.ClaimKey{claimA, claimB}); err == nil {
		t.Fatal("the claim of another connection was given")
	}
	if _, ok := table.Holder(claimA); ok {
		t.Fatal("a claim of a call that failed was given")
	}
	if len(table.ClaimsOf(2)) != 0 {
		t.Fatalf("the connection 2 holds %v", table.ClaimsOf(2))
	}
}

func TestReleaseFreesEveryClaimOfTheConnectionAndReturnsThemInOrder(t *testing.T) {
	table := delivery.NewClaimTable()
	if err := table.Attach(1, []delivery.ClaimKey{claimA, claimB}); err != nil {
		t.Fatal(err)
	}
	if got := table.Release(1); !slices.Equal(got, []delivery.ClaimKey{claimA, claimB}) {
		t.Fatalf("released %v", got)
	}
	if _, ok := table.Holder(claimB); ok {
		t.Fatal("a claim is still held after the release")
	}
	if err := table.Attach(2, []delivery.ClaimKey{claimB}); err != nil {
		t.Fatalf("a free claim was not given: %v", err)
	}
}
