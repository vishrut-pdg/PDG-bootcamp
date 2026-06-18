# PDG Bootcamp for New Joinees

Welcome to the **PDG (Product/Data/General) Bootcamp** — a structured onboarding program designed to bring new joinees up to speed with the fundamentals of data science, machine learning, and modern cloud-native engineering used across our teams.

This repository contains hands-on exercises, reference notebooks, and projects covering everything from Python fundamentals to deploying GPU-enabled workloads on Google Kubernetes Engine.

---

## Modules

| Module | Topic | Format |
|--------|-------|--------|
| 00 | Python Fundamentals | Jupyter Notebooks |
| 01 | Data Programming | Jupyter Notebooks |
| 02 | Mathematical Operations | Jupyter Notebooks |
| 03 | Visualization Basics | Jupyter Notebooks |
| 04 | Exploratory Data Analysis | Jupyter Notebooks |
| 05 | Machine Learning Basics | Jupyter Notebooks |
| 06 | Linear Regression | Jupyter Notebooks |
| 07 | Logistic Regression | Jupyter Notebooks |
| 08 | Support Vector Machines | Jupyter Notebooks |
| 09 | Decision Trees and Forests | Jupyter Notebooks |
| 10 | Deep Learning Basics | Jupyter Notebooks |
| 11 | Go Microservices & Docker | Markdown + Code Scaffolds |
| 12 | Google Cloud Platform Basics | Markdown + Hands-on Tasks |
| 13 | Google Kubernetes Engine with CUDA | Markdown + Kubernetes Manifests |

---

## How to Use This Repository

1. **Work through modules in order.** Early modules build foundations for later ones.
2. **Open Jupyter notebooks** in each module folder and complete the exercises.
3. **For modules 11–13**, follow the `Exercise.md` instructions and use the provided code scaffolds (Go service, Dockerfile, Kubernetes manifests, etc.).
4. **Commit your progress** as you complete each module.
5. **Ask questions** — the goal is learning, not perfection.

### Running Jupyter Notebooks

If you haven't already, create and activate a virtual environment:

```bash
python3 -m venv venv
source venv/bin/activate
pip install jupyter numpy pandas matplotlib scikit-learn
```

Then start Jupyter:

```bash
jupyter notebook
```

---

## Tools & Technologies Covered

- **Programming:** Python, Go
- **Data & ML:** NumPy, Pandas, Matplotlib, Scikit-learn, TensorFlow/Keras
- **Visualization:** Matplotlib, Seaborn
- **Backend Engineering:** Go, REST APIs
- **Containers & Orchestration:** Docker, Docker Compose, Kubernetes
- **Cloud Platform:** Google Cloud Platform (GCP), GKE, Cloud Storage, Compute Engine
- **GPU Workloads:** CUDA on Kubernetes

---

## Contribution Notes

This bootcamp is a living curriculum. If you spot outdated links, unclear instructions, or want to propose new exercises, please open a pull request or reach out to the onboarding team.

---

Happy learning! 🚀
