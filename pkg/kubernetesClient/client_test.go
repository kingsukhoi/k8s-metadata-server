package kubernetesClient

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
)

func TestClient_GetPodByIP(t *testing.T) {

	type args struct {
		ctx context.Context
		ip  string
	}
	tests := []struct {
		name    string
		args    args
		want    *corev1.Pod
		wantErr bool
	}{
		{
			name: "test 1",
			args: args{
				ctx: context.Background(),
				ip:  "10.0.2.226", // put an ip here for testing
			},
			want:    &corev1.Pod{},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := NewClient()
			if err != nil {
				t.Fatal(err)
			}
			got, err := c.GetPodByIP(tt.args.ctx, tt.args.ip)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetPodByIP() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			gotBytes, _ := json.MarshalIndent(got, "", "  ")
			t.Log(string(gotBytes))

			//if !reflect.DeepEqual(got, tt.want) {
			//	t.Errorf("GetPodByIP() got = %v, want %v", got, tt.want)
			//}
		})
	}
}

func TestClient_GetTokenOnBehalfOfServiceAccount(t *testing.T) {
	type args struct {
		namespace      string
		serviceAccount string
		duration       time.Duration
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "test 1",
			args: args{
				namespace:      "default",
				serviceAccount: "default",
				duration:       10 * time.Minute,
			},
			want:    "",
			wantErr: false,
		}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := NewClient()
			if err != nil {
				t.Fatal(err)
			}

			got, err := c.GetTokenOnBehalfOfServiceAccount(context.Background(), tt.args.namespace, tt.args.serviceAccount, tt.args.duration)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetTokenOnBehalfOfServiceAccount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			t.Log(got)
		})
	}
}
