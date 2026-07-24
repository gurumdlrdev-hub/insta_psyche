# INSTA PSYCHE

## Over View
Insta Psyche is a psychology analysis tool built during my international remote internship.
It interprets Instagram profile data (profile pictures, posts, highlights, stories, and following patterns) to uncover behavioral traits and mindset insights.

## Key Achievements
- Designed and implemented the entire algorithm and system in 4 days (~3000 lines of code).
- Applied modular design to handle 31+ behavioral categories.
- Built a full‑stack solution using Golang, PostgreSQL, Docker, and HTML/CSS.
- Delivered a working prototype under tight deadlines, demonstrating planning, execution speed, and problem‑solving ability.

## Tech Highlights
- **Backend:** Golang (Gin framework)
- **Database:** PostgreSQL (custom schema)
- **Frontend:** HTML/CSS forms for analysis modules
- **Deployment:** Dockerized for portability

## Skills Demonstrated
- Algorithm design and rapid prototyping
- Large‑scale coding under time constraints
- Remote collaboration across international teams
- Practical exposure to containerization and database integration

## Architecture Diagram
┌──────────────────────────────────────────┐
│           Client Side Browser            │
└────────────────────┬─────────────────────┘
                     │
              (HTTPS Request)
                     │
                     ▼
┌──────────────────────────────────────────┐
│            Cloud Infrastructure          │
│                                          │
│  ┌────────────────────────────────────┐  │
│  │          Docker Container          │  │
│  │                                    │  │
│  │  ┌──────────────────────────────┐  │  │
│  │  │  Auth Engine (Login / Signup)│  │  │
│  │  └──────────────┬───────────────┘  │  │
│  │                 │                  │  │
│  │                 ▼                  │  │
│  │  ┌──────────────────────────────┐  │  │
│  │  │   Home Page / Dashboard UI   │  │  │
│  │  └──────────────┬───────────────┘  │  │
│  │                 │                  │  │
│  │                 ▼                  │  │
│  │  ┌──────────────────────────────┐  │  │
│  │  │ Psychology Analysis Engine   │  │  │
│  │  │  ├── Profile Picture Analysis│  │  │
│  │  │  ├── Story Analysis          │  │  │
│  │  │  ├── Highlights Analysis     │  │  │
│  │  │  ├── Following Analysis      │  │  │
│  │  │  └── Post Analysis           │  │  │
│  │  └──────────────┬───────────────┘  │  │
│  └─────────────────┼──────────────────┘  │
└────────────────────┼─────────────────────┘
                     │
        (Secure Database Connection)
                     │
                     ▼
┌──────────────────────────────────────────┐
│        PostgreSQL Cloud Database         │
│      (User Credentials & Analytics)      │
└──────────────────────────────────────────┘
                     
## Project Structure
<details>
<summary>Click to expand</summary>
</details>
INSTA PSYCHE/
│── assets/
│   ├── follow.html
│   ├── highlight.html
│   ├── home.html
│   ├── login.html
│   ├── post.html
│   ├── profile.html
│   ├── story.html
│── Dockerfile
│── go.mod
│── go.sum
│── insta_psychedb.sql
│── main.go

## Installation & Setup
### Clone the Repository
`https://github.com/gurumdlrdev-hub/insta_psyche.git`
`cd insta-psyche`
### Build Docker Image
`docker build -t insta-psyche .`
### Run Container
`docker run -p 8080:8080 insta-psyche`
### Access via Browser
`http://localhost:2424`

## Usage
- Algorithm planning before coding
- Writing large-scale programs under tight deadlines
- Remote collaboration in an international internship
- Practical exposure to Docker, PostgreSQL, and Golang

## Author
Guru - Software Engineering Intern
Focused on backend development, algorithms, and scalable systems.
