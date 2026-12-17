package billingbudgets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/go-cty/cty"
	ctymsgpack "github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"google.golang.org/api/googleapi"

	"github.com/hashicorp/terraform-provider-google/google/tpgresource"
	transport_tpg "github.com/hashicorp/terraform-provider-google/google/transport"
)

func TestUnitBillingBudget_spendCapAddedCustomizeDiff(t *testing.T) {
	t.Parallel()

	configured := []interface{}{
		map[string]interface{}{"input_state": "CONFIGURED"},
	}
	lifted := []interface{}{
		map[string]interface{}{"input_state": "AWAITING_NEXT_PERIOD"},
	}

	cases := map[string]struct {
		id       string
		before   interface{}
		after    interface{}
		forceNew bool
	}{
		"new resource with spend_cap": {
			id:       "",
			before:   []interface{}{},
			after:    configured,
			forceNew: false,
		},
		"spend_cap added": {
			id:       "billingAccounts/000000-000000-000000/budgets/budget",
			before:   []interface{}{},
			after:    configured,
			forceNew: true,
		},
		"spend_cap added, no prior value": {
			id:       "billingAccounts/000000-000000-000000/budgets/budget",
			before:   nil,
			after:    configured,
			forceNew: true,
		},
		"spend_cap removed": {
			id:       "billingAccounts/000000-000000-000000/budgets/budget",
			before:   configured,
			after:    []interface{}{},
			forceNew: false,
		},
		"spend_cap kept": {
			id:       "billingAccounts/000000-000000-000000/budgets/budget",
			before:   configured,
			after:    configured,
			forceNew: false,
		},
		"spend_cap kept, input_state changed": {
			id:       "billingAccounts/000000-000000-000000/budgets/budget",
			before:   configured,
			after:    lifted,
			forceNew: false,
		},
		"no spend_cap": {
			id:       "billingAccounts/000000-000000-000000/budgets/budget",
			before:   []interface{}{},
			after:    []interface{}{},
			forceNew: false,
		},
	}

	for tn, tc := range cases {
		tc := tc
		t.Run(tn, func(t *testing.T) {
			t.Parallel()
			d := &tpgresource.ResourceDiffMock{
				Before: map[string]interface{}{"spend_cap": tc.before},
				After:  map[string]interface{}{"spend_cap": tc.after},
			}
			if err := billingBudgetSpendCapAddedCustomizeDiffFunc(d, tc.id); err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if d.IsForceNew != tc.forceNew {
				t.Errorf("ForceNew = %t, want %t", d.IsForceNew, tc.forceNew)
			}
		})
	}
}

func TestUnitBillingBudget_flattenSpendCap(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		apiResp         interface{}
		stateInputState string
		want            interface{}
	}{
		"nil response": {
			apiResp: nil,
			want:    nil,
		},
		"empty map response": {
			apiResp: map[string]interface{}{},
			want:    nil,
		},
		"import defaults input_state to CONFIGURED": {
			apiResp: map[string]interface{}{
				"outputState": "CONFIGURED",
				"reconciling": false,
			},
			want: []interface{}{
				map[string]interface{}{
					"input_state":  "CONFIGURED",
					"output_state": "CONFIGURED",
					"reconciling":  false,
				},
			},
		},
		"preserves state input_state when omitted by API": {
			apiResp: map[string]interface{}{
				"outputState": "AWAITING_NEXT_PERIOD",
				"reconciling": true,
			},
			stateInputState: "AWAITING_NEXT_PERIOD",
			want: []interface{}{
				map[string]interface{}{
					"input_state":  "AWAITING_NEXT_PERIOD",
					"output_state": "AWAITING_NEXT_PERIOD",
					"reconciling":  true,
				},
			},
		},
		"ignores empty API inputState and falls back to state": {
			apiResp: map[string]interface{}{
				"inputState":  "",
				"outputState": "ENFORCED",
				"reconciling": false,
			},
			stateInputState: "AWAITING_NEXT_PERIOD",
			want: []interface{}{
				map[string]interface{}{
					"input_state":  "AWAITING_NEXT_PERIOD",
					"output_state": "ENFORCED",
					"reconciling":  false,
				},
			},
		},
		"ignores STATE_UNSPECIFIED API inputState and falls back to state": {
			apiResp: map[string]interface{}{
				"inputState":  "STATE_UNSPECIFIED",
				"outputState": "ENFORCED",
				"reconciling": false,
			},
			stateInputState: "AWAITING_NEXT_PERIOD",
			want: []interface{}{
				map[string]interface{}{
					"input_state":  "AWAITING_NEXT_PERIOD",
					"output_state": "ENFORCED",
					"reconciling":  false,
				},
			},
		},
		"ignores STATE_UNSPECIFIED API inputState on import and defaults to CONFIGURED": {
			apiResp: map[string]interface{}{
				"inputState":  "STATE_UNSPECIFIED",
				"outputState": "CONFIGURED",
				"reconciling": false,
			},
			want: []interface{}{
				map[string]interface{}{
					"input_state":  "CONFIGURED",
					"output_state": "CONFIGURED",
					"reconciling":  false,
				},
			},
		},
		"uses API inputState when explicitly returned": {
			apiResp: map[string]interface{}{
				"inputState":  "AWAITING_NEXT_PERIOD",
				"outputState": "AWAITING_NEXT_PERIOD",
				"reconciling": false,
			},
			stateInputState: "CONFIGURED",
			want: []interface{}{
				map[string]interface{}{
					"input_state":  "AWAITING_NEXT_PERIOD",
					"output_state": "AWAITING_NEXT_PERIOD",
					"reconciling":  false,
				},
			},
		},
	}

	for tn, tc := range cases {
		tc := tc
		t.Run(tn, func(t *testing.T) {
			t.Parallel()
			d := ResourceBillingBudgetsBudget().TestResourceData()
			if tc.stateInputState != "" {
				if err := d.Set("spend_cap", []interface{}{
					map[string]interface{}{"input_state": tc.stateInputState},
				}); err != nil {
					t.Fatalf("failed to seed spend_cap state: %s", err)
				}
			}
			got := flattenBillingBudgetsBudgetSpendCap(tc.apiResp, d, nil)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("flattenBillingBudgetsBudgetSpendCap() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

// billingBudgetApplyAgainstFakeAPI updates input_state from CONFIGURED to
// AWAITING_NEXT_PERIOD through the provider server against a fake API. respond
// gets the number of the PATCH so far (0 for other requests). The 30s update
// timeout makes a wrong retry fail the test instead of hanging for 20 minutes.
func billingBudgetApplyAgainstFakeAPI(t *testing.T, respond func(w http.ResponseWriter, patch int32)) (patches int32, resp *tfprotov5.ApplyResourceChangeResponse, inputState string) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var patch int32
		if r.Method == http.MethodPatch {
			patch = n.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		respond(w, patch)
	}))
	defer srv.Close()

	res := ResourceBillingBudgetsBudget()
	p := &schema.Provider{ResourcesMap: map[string]*schema.Resource{"google_billing_budget": res}}
	p.SetMeta(&transport_tpg.Config{
		Client:          srv.Client(),
		UserAgent:       "unit-test",
		CustomEndpoints: map[string]string{"billing_budgets_custom_endpoint": srv.URL + "/v1/"},
	})
	ty := res.CoreConfigSchema().ImpliedType()

	const id = "billingAccounts/000000-000000-000000/budgets/budget"
	toDynamic := func(inputState string) *tfprotov5.DynamicValue {
		v, err := schema.StateValueFromInstanceState(&terraform.InstanceState{ID: id, Attributes: map[string]string{
			"id":                                id,
			"name":                              "budget",
			"billing_account":                   "000000-000000-000000",
			"deletion_policy":                   "DELETE",
			"amount.#":                          "1",
			"amount.0.specified_amount.#":       "1",
			"amount.0.specified_amount.0.units": "100",
			"budget_filter.#":                   "1",
			"budget_filter.0.calendar_period":   "MONTH",
			"spend_cap.#":                       "1",
			"spend_cap.0.input_state":           inputState,
			"spend_cap.0.output_state":          "CONFIGURED",
		}}, ty)
		if err != nil {
			t.Fatal(err)
		}
		b, err := ctymsgpack.Marshal(v, ty)
		if err != nil {
			t.Fatal(err)
		}
		return &tfprotov5.DynamicValue{MsgPack: b}
	}
	private, err := json.Marshal(map[string]interface{}{
		schema.TimeoutKey: map[string]interface{}{schema.TimeoutUpdate: (30 * time.Second).Nanoseconds()},
	})
	if err != nil {
		t.Fatal(err)
	}

	planned := toDynamic("AWAITING_NEXT_PERIOD")
	resp, err = schema.NewGRPCProviderServer(p).ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "google_billing_budget",
		PriorState:     toDynamic("CONFIGURED"),
		PlannedState:   planned,
		PlannedPrivate: private,
		Config:         planned,
	})
	if err != nil {
		t.Fatal(err)
	}
	state, err := ctymsgpack.Unmarshal(resp.NewState.MsgPack, ty)
	if err != nil {
		t.Fatal(err)
	}
	return n.Load(), resp, state.GetAttr("spend_cap").Index(cty.NumberIntVal(0)).GetAttr("input_state").AsString()
}

// A refused PATCH (4xx) is not retried, and the planned input_state does not
// stay in state. A 501 is not retried either, but keeps the planned value.
func TestUnitBillingBudget_refusedUpdateKeepsPriorInputState(t *testing.T) {
	t.Parallel()

	for code, want := range map[int]string{
		http.StatusBadRequest:     "CONFIGURED",
		http.StatusForbidden:      "CONFIGURED",
		http.StatusNotImplemented: "AWAITING_NEXT_PERIOD",
	} {
		code, want := code, want
		t.Run(http.StatusText(code), func(t *testing.T) {
			t.Parallel()
			patches, _, inputState := billingBudgetApplyAgainstFakeAPI(t, func(w http.ResponseWriter, _ int32) {
				w.WriteHeader(code)
				fmt.Fprintf(w, `{"error":{"code":%d,"message":"refused"}}`, code)
			})
			if patches != 1 {
				t.Errorf("PATCH requests = %d, want 1", patches)
			}
			if inputState != want {
				t.Errorf("input_state = %q, want %q", inputState, want)
			}
		})
	}
}

// A PATCH refused while a lift is pending is retried until the API accepts it.
func TestUnitBillingBudget_liftPendingUpdateIsRetried(t *testing.T) {
	t.Parallel()

	patches, resp, inputState := billingBudgetApplyAgainstFakeAPI(t, func(w http.ResponseWriter, patch int32) {
		if patch == 1 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":{"code":400,"message":"Spend Cap cannot be modified because it is in state: SPEND_CAP_LIFT_PENDING, last transition time: 2026-12-14T00:00:00Z","status":"FAILED_PRECONDITION"}}`))
			return
		}
		w.Write([]byte(`{"name":"billingAccounts/000000-000000-000000/budgets/budget","amount":{"specifiedAmount":{"units":"100"}},"budgetFilter":{"calendarPeriod":"MONTH"},"spendCap":{"outputState":"AWAITING_NEXT_PERIOD"}}`))
	})
	if patches != 2 || len(resp.Diagnostics) != 0 || inputState != "AWAITING_NEXT_PERIOD" {
		t.Errorf("PATCH requests = %d, diagnostics = %v, input_state = %q; want 2, none, AWAITING_NEXT_PERIOD", patches, resp.Diagnostics, inputState)
	}
}

func TestUnitBillingBudget_isSpendCapLiftPendingError(t *testing.T) {
	t.Parallel()

	const liftPending = "Spend Cap cannot be modified because it is in state: SPEND_CAP_LIFT_PENDING, last transition time: 2026-12-01T10:00:00.000000Z"

	cases := map[string]struct {
		err  error
		want bool
	}{
		"lift pending in Message": {
			err:  &googleapi.Error{Code: 400, Message: liftPending},
			want: true,
		},
		"lift pending in Body only": {
			err:  &googleapi.Error{Code: 400, Body: `{"error":{"code":400,"message":"` + liftPending + `","status":"FAILED_PRECONDITION"}}`},
			want: true,
		},
		"lift pending wrapped": {
			err:  fmt.Errorf("Error updating Budget: %w", &googleapi.Error{Code: 400, Message: liftPending}),
			want: true,
		},
		"configured to awaiting next period": {
			err: &googleapi.Error{Code: 400, Message: "A spend cap in the CONFIGURED state can't be set to AWAITING_NEXT_PERIOD. Only an ENFORCED spend cap can be set to AWAITING_NEXT_PERIOD."},
		},
		"awaiting next period must send configured": {
			err: &googleapi.Error{Code: 400, Message: "Spend cap is in state AWAITING_NEXT_PERIOD, input_state must be set to CONFIGURED, but got: AWAITING_NEXT_PERIOD"},
		},
		"enforced to configured": {
			err: &googleapi.Error{Code: 400, Message: "A spend cap in the ENFORCED state can't be set to CONFIGURED."},
		},
		"update mask": {
			err: &googleapi.Error{Code: 400, Message: "Updating a spend cap budget requires 'spend_cap' or 'spend_cap.input_state' in the update mask."},
		},
		"cost view overlap": {
			err: &googleapi.Error{Code: 400, Message: "Overlap detected with existing cost view ..."},
		},
		"non-API error": {
			err: errors.New("Spend Cap cannot be modified because it is in state: SPEND_CAP_LIFT_PENDING"),
		},
		"nil": {},
	}

	for name, tc := range cases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, reason := IsBillingBudgetSpendCapLiftPendingError(tc.err)
			if got != tc.want {
				t.Errorf("IsBillingBudgetSpendCapLiftPendingError() = %v, want %v", got, tc.want)
			}
			if got && reason == "" {
				t.Errorf("want a reason for a retried error")
			}
		})
	}
}
