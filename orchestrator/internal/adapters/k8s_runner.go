package adapters

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// K8sRunner implements ports.ExecutionSandbox
type K8sRunner struct {
	clientset *kubernetes.Clientset
	namespace string
}

// NewK8sRunner initializes the connection to your local cluster
func NewK8sRunner() *K8sRunner {
	// Find the local kubeconfig file
	var kubeconfig string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = filepath.Join(home, ".kube", "config")
	} else {
		log.Fatalf("Cannot find home directory for kubeconfig")
	}

	// Build the configuration from the kubeconfig file
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		log.Fatalf("Failed to build kubeconfig: %v", err)
	}

	// Create the clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		log.Fatalf("Failed to create K8s clientset: %v", err)
	}

	return &K8sRunner{
		clientset: clientset,
		namespace: "chief-ai",
	}
}

// Execute spins up an ephemeral Job to run the LLM-generated command
func (k *K8sRunner) Execute(ctx context.Context, agentRole string, command string) (string, error) {
	jobsClient := k.clientset.BatchV1().Jobs(k.namespace)

	// Generate a unique name for this execution pod
	jobName := fmt.Sprintf("agent-worker-%s", agentRole)

	// Define the Kubernetes Job
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			GenerateName: jobName + "-", // K8s will append a random string
		},
		Spec: batchv1.JobSpec{
			// If it fails, do not endlessly retry. Just fail.
			BackoffLimit: int32Ptr(0), 
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever,
					Containers: []corev1.Container{
						{
							Name:  "executor",
							// This is the local image we just built!
							Image: "chief-ai-worker:latest", 
							// CRITICAL: Tells K8s to use the local image instead of checking Docker Hub
							ImagePullPolicy: corev1.PullIfNotPresent, 
							Command: []string{
								"bash",
								"-c",
								command,
							},
						},
					},
				},
			},
		},
	}

	// Launch the Job into the cluster
	log.Printf("Deploying ephemeral worker pod to namespace: %s...\n", k.namespace)
	createdJob, err := jobsClient.Create(ctx, job, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to create worker job: %w", err)
	}

	log.Printf("Worker Job [%s] dispatched. Awaiting execution completion...", createdJob.Name)

	// 1. Poll Kubernetes until the Pod completes (Success or Failure)
	var podName string
	labelSelector := fmt.Sprintf("job-name=%s", createdJob.Name)
	
	for {
		pods, err := k.clientset.CoreV1().Pods(k.namespace).List(ctx, metav1.ListOptions{LabelSelector: labelSelector})
		if err == nil && len(pods.Items) > 0 {
			podName = pods.Items[0].Name
			phase := pods.Items[0].Status.Phase
			
			if phase == corev1.PodSucceeded || phase == corev1.PodFailed {
				break
			}
		}
		// Wait 2 seconds before checking K8s again
		time.Sleep(2 * time.Second) 
	}

	// 2. Fetch the standard output logs from the completed Pod
	req := k.clientset.CoreV1().Pods(k.namespace).GetLogs(podName, &corev1.PodLogOptions{})
	podLogs, err := req.Stream(ctx)
	if err != nil {
		return "", fmt.Errorf("error opening log stream: %w", err)
	}
	defer podLogs.Close()

	// 3. Read the logs into a string
	buf := new(bytes.Buffer)
	_, err = io.Copy(buf, podLogs)
	if err != nil {
		return "", fmt.Errorf("error copying pod logs: %w", err)
	}

	result := buf.String()
	log.Printf("==== SANDBOX EXECUTION RESULT ====\n%s\n==================================", result)
	
	return result, nil
}

// Helper function for pointer conversion
func int32Ptr(i int32) *int32 { return &i }