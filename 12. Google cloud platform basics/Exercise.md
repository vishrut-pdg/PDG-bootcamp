# Module 12: Google Cloud Platform Basics — Exercise

## Learning Objectives

By the end of this exercise, you should be able to:

1. Navigate the Google Cloud Console and understand project structure.
2. Use `gcloud` CLI to interact with GCP resources.
3. Create and manage a Cloud Storage bucket.
4. Launch and access a Compute Engine VM instance.
5. Understand IAM roles and service accounts at a beginner level.

---

## Prerequisites

- A Google Cloud account (free tier is sufficient).
- A GCP project with billing enabled.
- [Google Cloud SDK (`gcloud`)](https://cloud.google.com/sdk/docs/install) installed.

Verify your setup:

```bash
gcloud --version
gcloud auth list
gcloud config list project
```

---

## Part 1: Project & Authentication

### Tasks

1. Create a new GCP project (or use an existing one) for this bootcamp.
2. Set it as your active project in `gcloud`:
   ```bash
   gcloud config set project YOUR_PROJECT_ID
   ```
3. List available regions and note the one closest to you:
   ```bash
   gcloud compute regions list
   ```

---

## Part 2: Cloud Storage

### Tasks

1. Create a Cloud Storage bucket with a unique name:
   ```bash
   gsutil mb -l REGION gs://your-unique-bootcamp-bucket
   ```
2. Upload a sample file (e.g., a `README.txt` or a small CSV):
   ```bash
   echo "Hello GCP" > hello.txt
   gsutil cp hello.txt gs://your-unique-bootcamp-bucket/
   ```
3. List the contents of your bucket:
   ```bash
   gsutil ls gs://your-unique-bootcamp-bucket/
   ```
4. Make the file publicly readable (understand the security implications) and verify access via a browser:
   ```bash
   gsutil acl ch -u AllUsers:R gs://your-unique-bootcamp-bucket/hello.txt
   ```
5. (Optional) Restrict the bucket's public access and re-verify that direct browser access is blocked.

---

## Part 3: Compute Engine

### Tasks

1. Create a small VM instance:
   ```bash
   gcloud compute instances create bootcamp-vm \
     --zone=YOUR_ZONE \
     --machine-type=e2-micro \
     --image-family=debian-12 \
     --image-project=debian-cloud \
     --tags=http-server
   ```
2. Describe the instance and note its external IP:
   ```bash
   gcloud compute instances describe bootcamp-vm --zone=YOUR_ZONE
   ```
3. SSH into the VM:
   ```bash
   gcloud compute ssh bootcamp-vm --zone=YOUR_ZONE
   ```
4. Inside the VM, install a simple web server and verify it responds:
   ```bash
   sudo apt-get update
   sudo apt-get install -y nginx
   curl http://localhost
   exit
   ```
5. From your local machine, open the VM's external IP in a browser (allow HTTP traffic by creating a firewall rule if needed).
6. Delete the VM when done:
   ```bash
   gcloud compute instances delete bootcamp-vm --zone=YOUR_ZONE
   ```

---

## Part 4: IAM & Service Accounts

### Tasks

1. List IAM policies for your project:
   ```bash
   gcloud projects get-iam-policy YOUR_PROJECT_ID
   ```
2. Create a service account:
   ```bash
   gcloud iam service-accounts create bootcamp-sa \
     --display-name="Bootcamp Service Account"
   ```
3. Grant it the `roles/storage.objectViewer` role on your bucket:
   ```bash
   gsutil iam ch serviceAccount:bootcamp-sa@YOUR_PROJECT_ID.iam.gserviceaccount.com:roles/storage.objectViewer gs://your-unique-bootcamp-bucket
   ```
4. Explain in one paragraph why using a service account is preferable to using your personal credentials in production applications.

---

## Part 5: Cleanup

To avoid unexpected charges, delete the resources you created:

```bash
gsutil rm -r gs://your-unique-bootcamp-bucket
gcloud iam service-accounts delete bootcamp-sa@YOUR_PROJECT_ID.iam.gserviceaccount.com
```

---

## Conceptual Questions

Answer the following briefly:

1. What is the difference between a GCP project, a region, and a zone?
2. When would you use Cloud Storage instead of a Compute Engine persistent disk?
3. What does IAM stand for, and why is least-privilege access important?
4. What are the cost implications of leaving a VM running in GCP?

---

## Deliverables

Submit the following:

1. A short `ANSWERS.md` with your responses to the conceptual questions.
2. Screenshots or terminal logs showing successful completion of Parts 1–4 (optional but recommended).
3. A note confirming that all resources were cleaned up.

---

## References

- [Google Cloud Console](https://console.cloud.google.com/)
- [gcloud CLI Cheat Sheet](https://cloud.google.com/sdk/docs/cheatsheet)
- [Cloud Storage Documentation](https://cloud.google.com/storage/docs)
- [Compute Engine Documentation](https://cloud.google.com/compute/docs)
- [IAM Overview](https://cloud.google.com/iam/docs/overview)
