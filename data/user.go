package data

type Social struct {
	Platform string
	URL      string
	Display  string // Optional display text
}

type Education struct {
	ID          string
	Degree      string
	Institution string
	Location    string
	StartDate   string
	EndDate     string
	GPA         string
	Description string
}

type Experience struct {
	ID           string
	Type         string
	Title        string
	Company      string
	Location     string
	StartDate    string
	EndDate      string
	Description  string
	Achievements []string
}

type SkillCategory struct {
	Name   string
	Skills []string
}

type Project struct {
	ID           string
	Title        string
	Description  string
	Technologies []string
	Achievements []string
	GitHubURL    string
	Featured     bool
}

type User struct {
	Name       string
	Bio        string
	Taglines   []string
	Socials    []Social
	Education  []Education
	Experience []Experience
	Skills     []SkillCategory
	Projects   []Project
}

func GetUser() User {
	return User{
		Name: "Hemanithin K S",
		Bio: `Full Stack Developer and Automation Engineer. Also an AI Enthusiast.
Working as a Software Developer at @Celcom Solutions.`,
		Taglines: []string{
			"Full Stack AI Enthusiast",
			"Automation Engineer",
		},
		Socials: []Social{
			{Platform: "GitHub", URL: "https://github.com/hemanithin"},
			{Platform: "LinkedIn", URL: "https://www.linkedin.com/in/hemanithin/"},
			{Platform: "Email", URL: "mailto:hemanithinks2003@gmail.com", Display: "hemanithinks2003@gmail.com"},
			{Platform: "Phone", URL: "tel:+918608100249", Display: "+91 8608100249"},
		},
		Education: []Education{
			{
				ID:          "university-1",
				Degree:      "B.Tech in Computer Science and Engineering",
				Institution: "Saveetha School of Engineering",
				Location:    "Chennai, India",
				StartDate:   "October 2021",
				EndDate:     "July 2025",
				GPA:         "8.5/10.0",
			},
			{
				ID:          "school-1",
				Degree:      "High School (Class I - XII)",
				Institution: "Sri Vijay Vidyasharam",
				Location:    "Tamil Nadu, India",
				StartDate:   "2009",
				EndDate:     "2021",
				GPA:         "477/500 (Class XII), 460/500 (Class X)",
				Description: "Completed Class I to XII under CBSE curriculum.",
			},
		},
		Experience: []Experience{
			{
				ID:        "job-1",
				Type:      "work",
				Title:     "Junior Consultant",
				Company:   "Celcom Solutions",
				Location:  "Chennai, India",
				StartDate: "February 2025",
				EndDate:   "Present",
				Description: `Specializing in Oracle Billing (BRM/PDC/ECE) and High-Volume Spring Boot Development.
Architecting a generic framework for processing high-volume data streams.`,
				Achievements: []string{
					"Built a generic Spring Boot framework to process high-volume data using multi-threading and optimized schedulers.",
					"Developed a unified notification system (Email, SMS, Teams) for real-time alerting.",
					"Developed and customized Oracle BRM logic by writing custom opcodes and editing policy opcodes.",
					"Created and configured extensive product offerings using Oracle Pricing Design Center (PDC).",
					"Utilized Seagull and ECE Simulator for rigorous testing of the Elastic Charging Engine (ECE).",
					"Mastered core BRM data structures including Storable Classes and Flists.",
				},
			},
			{
				ID:          "leadership-1",
				Type:        "leadership",
				Title:       "Chief Symposium Technical Coordinator",
				Company:     "Saveetha School of Engineering",
				Location:    "Chennai, India",
				StartDate:   "2023",
				EndDate:     "2024",
				Description: `Led the technical committee for the college symposium. Oversaw the development and management of the event website and registration forms.`,
				Achievements: []string{
					"Managed technical operations for the entire symposium event",
					"Developed and maintained the event website and registration forms",
					"Implemented automated payment verification by validating user IDs in transactions",
				},
			},
		},
		Skills: []SkillCategory{
			{Name: "Languages", Skills: []string{"Python", "Java", "C", "SQL", "Shell Scripting"}},
			{Name: "Frameworks", Skills: []string{"Spring Boot", "FastAPI", "Flask", "Uvicorn", "n8n"}},
			{Name: "Databases", Skills: []string{"PostgreSQL", "Oracle DB", "MySQL", "Redis", "Supabase", "Pinecone"}},
			{Name: "Blockchain/Web3", Skills: []string{"Oracle BRM", "Oracle ECE", "Oracle PDC", "Telecom Domain", "RAG", "REST API Design"}},
			{Name: "Cloud/DevOps", Skills: []string{"AWS", "Docker", "Kubernetes", "Kind", "Ansible", "Argo CD/CLI", "GitHub Actions", "Linux", "Render", "Postman", "Cloudflare"}},
		},
		Projects: []Project{
			{
				ID:           "seedr-api",
				Title:        "Seedr API Manager",
				Description:  "High-performance Async Seedr API wrapper using FastAPI",
				Technologies: []string{"Python", "FastAPI", "AsyncIO", "Seedr API", "VLC Integration"},
				Achievements: []string{
					"Implemented smart torrent adding to prevent storage quota issues",
					"Developed auto-download workflow with polling automation",
					"Integrated local VLC playback control for direct streaming",
					"Built high-performance async file management system",
				},
				GitHubURL: "https://github.com/hemanithin/seedr-api",
				Featured:  true,
			},
			{
				ID:           "ytdlp-online",
				Title:        "ytdlp.online API Wrapper",
				Description:  "FastAPI wrapper for yt-dlp with SSE streaming progress",
				Technologies: []string{"Python", "FastAPI", "yt-dlp", "SSE"},
				Achievements: []string{
					"Implemented real-time progress tracking using SSE streaming",
					"Designed flexible API with generic, custom, and synchronous endpoints",
					"Added support for playlist downloading and audio extraction",
					"Enabled full CORS support for easy frontend integration",
				},
				GitHubURL: "https://github.com/hemanithin/ytdlp-online",
				Featured:  true,
			},
			{
				ID:           "spring-boot-client-framework",
				Title:        "Spring Boot Client Project",
				Description:  "Generic Spring Boot Framework for High-Volume Data Processing",
				Technologies: []string{"Spring Boot", "Java Concurrency", "Multi-threading", "Schedulers", "Notification Services"},
				Achievements: []string{
					"Architected a generic framework capable of processing high-volume datasets with low latency",
					"implemented efficient multi-threading patterns to maximize throughput",
					"Built a centralized notification service integrating Email, SMS, and Microsoft Teams",
					"Designed robust schedulers for orchestrating complex background tasks",
				},
				Featured: true,
			},
			{
				ID:           "homelab-networking",
				Title:        "Home Lab Cloudflare Networking",
				Description:  "Home server setup with Cloudflare Tunnels and Workers",
				Technologies: []string{"Ubuntu Server", "Cloudflare Tunnels", "Cloudflare Workers", "DNS Management"},
				Achievements: []string{
					"Converted local hardware into a functional Ubuntu server",
					"Bypassed CGNAT restrictions using Cloudflare Tunnels",
					"Secured remote access for VNC and SSH without port forwarding",
					"Managed custom DNS configurations for home network services",
				},
				Featured: false,
			},
		},
	}
}
