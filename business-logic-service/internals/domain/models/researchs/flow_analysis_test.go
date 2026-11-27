package models

import "testing"

func TestFlowAnalysisCalculateFlow(t *testing.T) {
	analysis := &FlowAnalysis{
		RecordedWaterSpeed: 1.234, // V (m/s)
		WidthSampleSite:    2.5,   // m
		HeightSampleSite:   2.0,   // average depth (m)
	}

	analysis.CalculateFlow()

	if analysis.SampleSiteSection != 5.0 {
		t.Errorf("expected SampleSiteSection (A = width * height) = 5.0, got %f", analysis.SampleSiteSection)
	}
	if analysis.CalculatedFlowQ != 6.170 {
		t.Errorf("expected CalculatedFlowQ (Q = A * V) = 6.170, got %f", analysis.CalculatedFlowQ)
	}
}

func TestFlowAnalysisCalculateFlowRounding(t *testing.T) {
	analysis := &FlowAnalysis{
		RecordedWaterSpeed: 3.456,
		WidthSampleSite:    1.111,
		HeightSampleSite:   1.111,
	}

	analysis.CalculateFlow()

	// Area 1.234321 must round to 2 decimals: 1.23
	if analysis.SampleSiteSection != 1.23 {
		t.Errorf("expected SampleSiteSection rounded to 1.23, got %f", analysis.SampleSiteSection)
	}
	// Flow 1.23 * 3.456 = 4.25088 must round to 3 decimals: 4.251
	if analysis.CalculatedFlowQ != 4.251 {
		t.Errorf("expected CalculatedFlowQ rounded to 4.251, got %f", analysis.CalculatedFlowQ)
	}
}
