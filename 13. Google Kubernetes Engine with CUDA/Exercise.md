# Module 13: Google Kubernetes Engine with CUDA — Exercise

## Learning Objectives

By the end of this exercise, you should be able to:

1. Understand the basics of Kubernetes: Pods, Deployments, Services, and Nodes.
2. Create a Google Kubernetes Engine (GKE) cluster.
3. Deploy a containerized application to GKE.
4. Request NVIDIA GPU resources in a Kubernetes manifest.
5. Understand the additional steps required to run CUDA workloads in Kubernetes.

---

## Prerequisites

- GCP project with billing enabled.
- `gcloud` CLI authenticated and configured.
- [kubectl](https://kubernetes.io/docs/tasks/tools/) installed.
- A GCP project with NVIDIA GPU quota (for GPU node pools).

Verify your tools:

```bash
gcloud --version
kubectl version --client
```

---

## Part 1: GKE Cluster Setup

### Tasks

1. Enable the required APIs:
   ```bash
   gcloud services enable container.googleapis.com
   gcloud services enable compute.googleapis.com
   ```
2. Create a standard GKE cluster with a CPU node pool:
   ```bash
   gcloud container clusters create bootcamp-gke \
     --zone=YOUR_ZONE \
     --num-nodes=2 \
     --machine-type=e2-medium \
     --enable-autorepair
   ```
3. Get cluster credentials for `kubectl`:
   ```bash
   gcloud container clusters get-credentials bootcamp-gke --zone=YOUR_ZONE
   ```
4. Verify nodes:
   ```bash
   kubectl get nodes
   ```

---

## Part 2: Deploy a Simple Application

The file `k8s/deployment.yaml` deploys a simple container to the cluster.

### Tasks

1. Inspect `k8s/deployment.yaml` and `k8s/service.yaml`.
2. Apply the manifests:
   ```bash
   kubectl apply -f k8s/
   ```
3. Wait for the Pod to be ready:
   ```bash
   kubectl get pods -w
   ```
4. Expose the service and access the application:
   ```bash
   kubectl get svc bootcamp-service
   ```
   If using `LoadBalancer`, wait for an external IP and open it in a browser or `curl` it.

---

## Part 3: Add a GPU Node Pool (CUDA Workloads)

> ⚠️ GPU node pools incur significant cost. Complete this part only if you have quota and remember to clean up afterwards.

### Tasks

1. Create a GPU node pool in your cluster:
   ```bash
   gcloud container node-pools create gpu-pool \
     --cluster=bootcamp-gke \
     --zone=YOUR_ZONE \
     --machine-type=n1-standard-4 \
     --accelerator=type=nvidia-tesla-t4,count=1 \
     --num-nodes=1 \
     --enable-autorepair
   ```
2. Install the NVIDIA GPU device plugin on the cluster:
   ```bash
   kubectl apply -f https://raw.githubusercontent.com/GoogleCloudPlatform/container-engine-accelerators/master/nvidia-driver-installer/cos/daemonset-preloaded.yaml
   ```
3. Verify GPU nodes appear:
   ```bash
   kubectl get nodes -L cloud.google.com/gke-accelerator
   ```

---

## Part 4: Deploy a CUDA-Enabled Workload

The file `k8s/cuda-job.yaml` defines a Kubernetes Job that requests a GPU and runs a CUDA-enabled container.

### Tasks

1. Inspect `k8s/cuda-job.yaml`.
2. Apply the job:
   ```bash
   kubectl apply -f k8s/cuda-job.yaml
   ```
3. Watch the job and pod status:
   ```bash
   kubectl get jobs
   kubectl get pods -w
   ```
4. View the logs to confirm the GPU was detected:
   ```bash
   kubectl logs job/cuda-info-job
   ```

### Fallback (No GPU Quota)

If you do not have GPU quota, change the container image to a CPU-only image (e.g., `python:3.11-slim`) and remove the `nvidia.com/gpu` resource request. Observe how Kubernetes schedules the Pod.

---

## Part 5: Scaling & Cleanup

### Tasks

1. Scale the CPU deployment to 3 replicas:
   ```bash
   kubectl scale deployment bootcamp-deployment --replicas=3
   kubectl get pods
   ```
2. Scale back down to 1.
3. Delete the GPU node pool (if created):
   ```bash
   gcloud container node-pools delete gpu-pool --cluster=bootcamp-gke --zone=YOUR_ZONE
   ```
4. Delete the GKE cluster to avoid ongoing charges:
   ```bash
   gcloud container clusters delete bootcamp-gke --zone=YOUR_ZONE
   ```

---

## Conceptual Questions

Answer the following briefly:

1. What is the role of a Kubernetes Deployment versus a Service?
2. Why do GPU workloads in Kubernetes require a device plugin and special drivers?
3. What happens if a Pod requests more GPU resources than are available on any node?
4. What are the trade-offs between using CPU-only and GPU-enabled node pools in the same cluster?

---

## Deliverables

Submit the following:

1. Updated Kubernetes manifests if you modified them.
2. A short `ANSWERS.md` with your responses to the conceptual questions.
3. Terminal output or screenshots showing cluster creation, Pod status, and cleanup confirmation.

---

## References

- [GKE Documentation](https://cloud.google.com/kubernetes-engine/docs)
- [kubectl Cheat Sheet](https://kubernetes.io/docs/reference/kubectl/cheatsheet/)
- [Scheduling GPUs in Kubernetes](https://kubernetes.io/docs/tasks/manage-gpus/scheduling-gpus/)
- [GKE GPU Guide](https://cloud.google.com/kubernetes-engine/docs/how-to/gpus)
- [CUDA on Docker](https://docs.nvidia.com/datacenter/cloud-native/container-toolkit/latest/install-guide.html)
