package agent

import (
	"context"
	"testing"
)

func TestFixedFlowWithoutLLM(t *testing.T) {
	svc, err := New(Config{FixedFlow: true})
	if err != nil {
		t.Fatalf("fixed flow New: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })

	id, err := svc.Start(map[string]any{"age": 30}, true, nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	ctx := context.Background()

	step, err := svc.PatientSay(ctx, id, "我发烧咽痛")
	if err != nil {
		t.Fatalf("first patient say: %v", err)
	}
	if step.Kind != StepAsk || step.DoctorSay == "" {
		t.Fatalf("first step = %+v, want ASK", step)
	}

	step, err = svc.PatientSay(ctx, id, "两天，最高 39 度")
	if err != nil {
		t.Fatalf("second patient say: %v", err)
	}
	if step.Kind != StepNeedTests || len(step.TestItems) != 1 || step.TestItems[0] != "血常规" {
		t.Fatalf("second step = %+v, want NEED_TESTS 血常规", step)
	}

	step, err = svc.SupplyTestResults(ctx, id, []TestResult{{Item: "血常规-白细胞", Value: "13.5x10^9/L"}})
	if err != nil {
		t.Fatalf("test results: %v", err)
	}
	if step.Kind != StepDrugQuery || len(step.DrugNames) != 1 {
		t.Fatalf("after tests = %+v, want DRUG_QUERY", step)
	}

	step, err = svc.SupplyDrugInfo(ctx, id, []DrugInfo{{Name: step.DrugNames[0], Spec: "每盒24粒x0.3g"}})
	if err != nil {
		t.Fatalf("drug info: %v", err)
	}
	if step.Kind != StepPurchase || len(step.Orders) != 1 || step.Orders[0].Quantity != 1 {
		t.Fatalf("after drug info = %+v, want PURCHASE quantity 1", step)
	}

	step, err = svc.SupplyPurchaseResult(ctx, id, []DrugPurchase{{Name: step.Orders[0].Name, Bought: true, Quantity: step.Orders[0].Quantity}})
	if err != nil {
		t.Fatalf("purchase result: %v", err)
	}
	if step.Kind != StepDone || step.Result == nil || step.Result.Plan != "MEDICATION" {
		t.Fatalf("after purchase = %+v, want DONE medication", step)
	}

	rec, err := svc.Export(id)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if rec.Outcome == nil || rec.EndedAt == nil {
		t.Fatalf("record missing outcome/end: %+v", rec)
	}
}

func TestFixedFlowWrongStep(t *testing.T) {
	svc, err := New(Config{FixedFlow: true})
	if err != nil {
		t.Fatalf("fixed flow New: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	id, _ := svc.Start(nil, true, nil)

	if _, err := svc.SupplyTestResults(context.Background(), id, nil); err != ErrWrongStep {
		t.Fatalf("SupplyTestResults before NEED_TESTS err = %v, want ErrWrongStep", err)
	}
}
