package service

import "testing"

func TestIsMidjourneyProviderQuotaFailure(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		want       bool
	}{
		{
			name:       "http rejection",
			statusCode: 403,
			body:       `{"error":{"code":"insufficient_quota","message":"account depleted"}}`,
			want:       true,
		},
		{
			name:       "midjourney failure code",
			statusCode: 200,
			body:       `{"code":4,"description":"user quota is not enough"}`,
			want:       true,
		},
		{
			name:       "success code one",
			statusCode: 200,
			body:       `{"code":1,"description":"user quota is not enough"}`,
		},
		{
			name:       "success code twenty one despite http failure",
			statusCode: 503,
			body:       `{"code":21,"description":"user quota is not enough"}`,
		},
		{
			name:       "ordinary error",
			statusCode: 400,
			body:       `{"code":4,"description":"invalid prompt"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isMidjourneyProviderQuotaFailure(test.statusCode, []byte(test.body)); got != test.want {
				t.Fatalf("isMidjourneyProviderQuotaFailure() = %t, want %t", got, test.want)
			}
		})
	}
}
