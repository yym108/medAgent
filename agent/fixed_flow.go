package agent

import (
	"context"
	"fmt"
	"time"
)

const (
	fixedStageInitial = iota
	fixedStageAsked
	fixedStageNeedTests
	fixedStageNeedDrugInfo
	fixedStageNeedPurchase
	fixedStageDone
)

const (
	fixedDoctorQuestion = "请补充发热持续多久、最高体温是多少？"
	fixedDrugName       = "布洛芬缓释胶囊"
	fixedAdvice         = "多休息，多饮水，按购药结果用药；三天后如不好转请复诊。"
)

func (s *Service) fixedPatientSay(ctx context.Context, id, message string) (Step, error) {
	_ = ctx
	sess, err := s.get(id)
	if err != nil {
		return Step{}, err
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	sess.lastActive = time.Now()
	if sess.closed() {
		return Step{}, ErrSessionClosed
	}
	sess.addTurn("patient", message)

	switch sess.fixedStage {
	case fixedStageInitial:
		sess.fixedStage = fixedStageAsked
		sess.addTurn("doctor", fixedDoctorQuestion)
		return Step{Kind: StepAsk, DoctorSay: fixedDoctorQuestion}, nil
	case fixedStageAsked:
		sess.fixedStage = fixedStageNeedTests
		sess.tested = true
		sess.addTurn("test_request", "血常规")
		return Step{Kind: StepNeedTests, TestItems: []string{"血常规"}}, nil
	default:
		return Step{}, ErrWrongStep
	}
}

func (s *Service) fixedSupplyTestResults(ctx context.Context, id string, results []TestResult) (Step, error) {
	_ = ctx
	sess, err := s.get(id)
	if err != nil {
		return Step{}, err
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	sess.lastActive = time.Now()
	if sess.closed() {
		return Step{}, ErrSessionClosed
	}
	if sess.fixedStage != fixedStageNeedTests {
		return Step{}, ErrWrongStep
	}
	for _, r := range results {
		sess.addTurn("test_result", r.Item+": "+r.Value)
	}
	sess.fixedStage = fixedStageNeedDrugInfo
	sess.addTurn("drug_query", fmt.Sprintf("[%s]", fixedDrugName))
	return Step{Kind: StepDrugQuery, DrugNames: []string{fixedDrugName}}, nil
}

func (s *Service) fixedSupplyDrugInfo(ctx context.Context, id string, infos []DrugInfo) (Step, error) {
	_ = ctx
	sess, err := s.get(id)
	if err != nil {
		return Step{}, err
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	sess.lastActive = time.Now()
	if sess.closed() {
		return Step{}, ErrSessionClosed
	}
	if sess.fixedStage != fixedStageNeedDrugInfo {
		return Step{}, ErrWrongStep
	}
	for _, di := range infos {
		sess.addTurn("drug_info", di.Name+": "+di.Spec)
	}
	sess.fixedStage = fixedStageNeedPurchase
	orders := []DrugOrder{{Name: fixedDrugName, Quantity: 1}}
	sess.addTurn("purchase_request", fmt.Sprintf("%v", orders))
	return Step{Kind: StepPurchase, Orders: orders}, nil
}

func (s *Service) fixedSupplyPurchaseResult(ctx context.Context, id string, results []DrugPurchase) (Step, error) {
	_ = ctx
	sess, err := s.get(id)
	if err != nil {
		return Step{}, err
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	sess.lastActive = time.Now()
	if sess.closed() {
		return Step{}, ErrSessionClosed
	}
	if sess.fixedStage != fixedStageNeedPurchase {
		return Step{}, ErrWrongStep
	}
	for _, r := range results {
		sess.addTurn("purchase_result", fmt.Sprintf("%s 购买=%v 数量=%d", r.Name, r.Bought, r.Quantity))
	}

	result := Result{
		Final: "ADVICE",
		Diagnosis: &Diagnosis{
			Name:       "急性上呼吸道感染",
			Basis:      "固定流程性能测试：发热咽痛并完成血常规、查药规格和购药闭环",
			Confidence: 0.86,
		},
		Plan: "MEDICATION",
		Medications: []Medication{{
			Name: fixedDrugName, Dosage: "0.3g", Schedule: "每日两次", Quantity: 1,
		}},
		Advice: fixedAdvice,
	}
	sess.addTurn("diagnosis", fmt.Sprintf("%s（%.2f）", result.Diagnosis.Name, result.Diagnosis.Confidence))
	sess.addTurn("advice", result.Advice)
	sess.fixedStage = fixedStageDone
	sess.status = stDone
	tm := nowSec()
	sess.record.EndedAt = &tm
	sess.record.Outcome = &result
	return Step{Kind: StepDone, Result: &result}, nil
}

func (s *Service) fixedReportVitals(ctx context.Context, id string, vitals map[string]any) (Step, error) {
	_, _ = ctx, vitals
	sess, err := s.get(id)
	if err != nil {
		return Step{}, err
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	sess.lastActive = time.Now()
	if sess.closed() {
		return Step{}, ErrSessionClosed
	}
	return Step{Kind: StepOK}, nil
}
