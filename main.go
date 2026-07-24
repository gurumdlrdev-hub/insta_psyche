package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// Following Category Struct
type FollowingCategory struct {
	HasFollowed   string
	CountInput    string
	TotalFollowed int
	SubChoice     int
}

// Claims Struct
type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// Global Variables
var db *sql.DB
var connstr string

var jwtSecret = []byte("my_super_secret_instapsyche_key")

// Middleware Authentication
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie("token")
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/")
			c.Abort()
			return
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.Redirect(http.StatusSeeOther, "/")
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

// Database link
func initDB() {
	connstr = os.Getenv("DATABASE_URL")
	if connstr == "" {
		connstr = "postgres://postgres:240907@localhost:5433/insta_psychedb?sslmode=disable"
	}

	var err error
	db, err = sql.Open("postgres", connstr)
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("PostgreSQL Connected Successfully!")

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		user_id SERIAL PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal("Failed to create table auto-magically:", err)
	} else {
		fmt.Println("Database Table 'users' is ready and verified!")
	}
}

// Api register
func apiregister(c *gin.Context) {
	userName := c.PostForm("username")
	passWord := c.PostForm("password")

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(passWord), bcrypt.DefaultCost)
	if err != nil {
		c.String(http.StatusInternalServerError, "Error hashing password")
		return
	}

	_, err = db.Exec("INSERT INTO users (username, password_hash) VALUES ($1, $2)", userName, hashedPassword)
	if err != nil {

		c.String(http.StatusConflict, fmt.Sprintf("Database Error: %v", err))
		return
	}
	c.String(http.StatusCreated, "Registration successful")
}

// login
func login(c *gin.Context) {
	userName := c.PostForm("username")
	passWord := c.PostForm("password")

	var storedUserID int
	var storedPasswordHash string

	err := db.QueryRow("SELECT user_id, password_hash FROM users WHERE username = $1", userName).Scan(&storedUserID, &storedPasswordHash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(storedPasswordHash), []byte(passWord)) != nil {
		c.String(http.StatusUnauthorized, "Invalid username or password")
		return
	}

	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		UserID:   storedUserID,
		Username: userName,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		c.String(http.StatusInternalServerError, "Token generation failed")
		return
	}

	c.SetCookie("token", tokenString, 86400, "/", "", false, true)
	c.Redirect(http.StatusSeeOther, "/mainmenu")
}

// log out
func logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.Redirect(http.StatusSeeOther, "/")
}

// main function
func main() {
	initDB()
	router := gin.Default()

	// route for Home Page (Login/Register UI)
	router.GET("/", homePage)
	router.POST("/login", login)
	router.POST("/register", apiregister)
	router.GET("/logout", logout)

	protected := router.Group("/")
	protected.Use(AuthMiddleware())
	{
		//ruote for home page
		protected.GET("/mainmenu", func(c *gin.Context) {
			c.HTML(http.StatusOK, "home.html", nil)
		})

		// route for Profile Picture
		protected.GET("/profilepicture", profilePictureReport)
		protected.POST("/profilepicture", profilepictureanalysis)

		// route for story Analysis
		protected.GET("/storyanalysis", storyReport)
		protected.POST("/storyanalysis", storyAnalysis)

		// route for Highlights Analysis
		protected.GET("/highlightanalysis", highLightsReport)
		protected.POST("/highlightanalysis", highLightsAnalysis)

		// route for Post Analysis
		protected.GET("/postanalysis", postAnalysisReport)
		protected.POST("/postanalysis", postAnalysis)

		// route for Follow Analysis
		protected.GET("/followinganalysis", followingAnalysisReport)
		protected.POST("/followinganalysis", followingAnalysis)
	}

	router.LoadHTMLGlob("assets/*")
	router.Run(":2424")
}

// Home page
func homePage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

// Profile Picture Report
func profilePictureReport(c *gin.Context) {

	c.HTML(http.StatusOK, "profile.html", nil)
}

// Profile Picture Analysis
func profilepictureanalysis(c *gin.Context) {
	profilepictureStr := c.PostForm("profile_choice")
	choice, _ := strconv.Atoi(profilepictureStr)

	var profileresult string

	switch choice {
	case 1:
		profileresult = "High Self-Esteem & Extraversion"
	case 2:
		profileresult = "Narcissistic Traits / Playful Mindset"
	case 3:
		profileresult = "Nostalgia & Inner Child Comfort"
	case 4:
		profileresult = "High Peer-Value & Extraversion"
	case 5:
		profileresult = "Family-Oriented & Strong Social Bonds"
	case 6:
		profileresult = "Romantic & Relationship-Focused"
	case 7:
		profileresult = "Openness to Experience"
	case 8:
		profileresult = "Escapism & Persona Projection"
	case 9:
		profileresult = "High Motivation & Goal-Oriented"
	case 10:
		profileresult = "Materialistic Passion & Status-Seeking"
	case 11:
		profileresult = "Dominance & Power Representation"
	case 12:
		profileresult = "Empathy & Companion Lover"
	case 13:
		profileresult = "Desire for Freedom"
	case 14:
		profileresult = "Fandom Identity & Admiration"
	case 15:
		profileresult = "Animal Lover & Compassionate Nature"
	case 16:
		profileresult = "Status-Seeking & Validation"
	case 17:
		profileresult = "High Privacy-Seeking & Low Social Confidence"
	case 18:
		profileresult = "Vulnerability or Selective Mystery"
	case 19:
		profileresult = "Neuroticism, Emotional Withdrawal or Extreme Privacy"
	case 20:
		profileresult = "Ideological Alignment & Wisdom-Seeking"
	case 21:
		profileresult = "Values-Driven & Identity-Seeking"
	default:
		profileresult = "You Chosen Wrong Number"
	}

	c.HTML(http.StatusOK, "profile.html", gin.H{
		"Psychology_Fact": profileresult,
	})

}

// Story Report
func storyReport(c *gin.Context) {
	c.HTML(http.StatusOK, "story.html", nil)

}

// Story Analysis
func storyAnalysis(c *gin.Context) {

	storyChoices := c.PostFormArray("story_choics[]")

	highestChoice := c.PostForm("story_count")
	highestNum, _ := strconv.Atoi(strings.TrimSpace(highestChoice))

	var weeklyResult string
	var highestResult string

	if len(storyChoices) == 0 {
		weeklyResult = "No weekly categories selected."
	} else {
		for _, choice := range storyChoices {
			switch choice {
			case "1":
				weeklyResult += "Defensive Mystique, Self-Conscious Presentation, Selective Introversion | "
			case "2":
				weeklyResult += "Social Belonging, High Extraversion, Shared Identity | "
			case "3":
				weeklyResult += "Emotional Grounding, Kinship Loyalty, Secure Attachment | "
			case "4":
				weeklyResult += "Fandom Admiration, Identity Alignment, Escapistic Connection | "
			case "5":
				weeklyResult += "Aesthetic Calmness, Environmental Mindfulness, Introverted Expression | "
			case "6":
				weeklyResult += "Nostalgic Escapism, Melancholic Retention, Sentimentality | "
			case "7":
				weeklyResult += "Anticipatory Dopamine, Optimistic Drive, Goal-Oriented Excitement | "
			case "8":
				weeklyResult += "Civic Responsibility, Ideological Activism, Opinionated Mindset | "
			case "9":
				weeklyResult += "Altruistic Empathy, Social Bond Validation, Peer Care | "
			case "10":
				weeklyResult += "Entrepreneurial Drive, Economic Loyalty, Status Building | "
			}
		}

		weeklyResult = strings.TrimSuffix(weeklyResult, " | ")
	}

	switch highestNum {
	case 1:
		highestResult = "Defensive Mystique, Self-Conscious Presentation, Selective Introversion"
	case 2:
		highestResult = "Social Belonging, High Extraversion, Shared Identity"
	case 3:
		highestResult = "Emotional Grounding, Kinship Loyalty, Secure Attachment"
	case 4:
		highestResult = "Fandom Admiration, Identity Alignment, Escapistic Connection"
	case 5:
		highestResult = "Aesthetic Calmness, Environmental Mindfulness, Introverted Expression"
	case 6:
		highestResult = "Nostalgic Escapism, Melancholic Retention, Sentimentality"
	case 7:
		highestResult = "Anticipatory Dopamine, Optimistic Drive, Goal-Oriented Excitement"
	case 8:
		highestResult = "Civic Responsibility, Ideological Activism, Opinionated Mindset"
	case 9:
		highestResult = "Altruistic Empathy, Social Bond Validation, Peer Care"
	case 10:
		highestResult = "Entrepreneurial Drive, Economic Loyalty, Status Building"
	default:
		highestResult = "Please enter a valid option number (1 to 10) in the box."
	}

	c.HTML(http.StatusOK, "story.html", gin.H{
		"Weekly_Fact":  weeklyResult,
		"Highest_Fact": highestResult,
	})
}

// Highlights Report
func highLightsReport(c *gin.Context) {

	c.HTML(http.StatusOK, "highlight.html", nil)

}

// Highlights Analysis
func highLightsAnalysis(c *gin.Context) {

	highlightChoices := c.PostFormArray("highlight_choices[]")

	highestChoice := c.PostForm("highlight_count")
	highestNum, _ := strconv.Atoi(strings.TrimSpace(highestChoice))

	var GeneralResult string
	var highestResult string

	if len(highlightChoices) == 0 {
		GeneralResult = "No weekly categories selected."
	} else {
		for _, choice := range highlightChoices {
			switch choice {
			case "1":
				GeneralResult += "Defensive Mystique, Self-Conscious Presentation, Selective Introversion | "
			case "2":
				GeneralResult += "Social Belonging, High Extraversion, Shared Identity | "
			case "3":
				GeneralResult += "Emotional Grounding, Kinship Loyalty, Secure Attachment | "
			case "4":
				GeneralResult += "Fandom Admiration, Identity Alignment, Escapistic Connection | "
			case "5":
				GeneralResult += "Aesthetic Calmness, Environmental Mindfulness, Introverted Expression | "
			case "6":
				GeneralResult += "Nostalgic Escapism, Melancholic Retention, Sentimentality | "
			case "7":
				GeneralResult += "Romantic Attachment Validation, Shared Identity Display, Devotion Reinforcement | "
			case "8":
				GeneralResult += "Civic Responsibility, Ideological Activism, Opinionated Mindset | "
			case "9":
				GeneralResult += "Social Affiliation Drive, Collective Joy Retention, Legacy Documenting | "
			case "10":
				GeneralResult += "Cathartic Processing, Melancholic Retention, Resilience Anchoring | "
			}
		}

		GeneralResult = strings.TrimSuffix(GeneralResult, " | ")
	}

	switch highestNum {
	case 1:
		highestResult = "Defensive Mystique, Self-Conscious Presentation, Selective Introversion"
	case 2:
		highestResult = "Social Belonging, High Extraversion, Shared Identity"
	case 3:
		highestResult = "Emotional Grounding, Kinship Loyalty, Secure Attachment"
	case 4:
		highestResult = "Fandom Admiration, Identity Alignment, Escapistic Connection"
	case 5:
		highestResult = "Aesthetic Calmness, Environmental Mindfulness, Introverted Expression"
	case 6:
		highestResult = "Nostalgic Escapism, Melancholic Retention, Sentimentality"
	case 7:
		highestResult = "Romantic Attachment Validation, Shared Identity Display, Devotion Reinforcement"
	case 8:
		highestResult = "Civic Responsibility, Ideological Activism, Opinionated Mindset"
	case 9:
		highestResult = "Social Affiliation Drive, Collective Joy Retention, Legacy Documenting"
	case 10:
		highestResult = "Cathartic Processing, Melancholic Retention, Resilience Anchoring"
	default:
		highestResult = "Please enter a valid option number (1 to 10) in the box."
	}

	c.HTML(http.StatusOK, "highlight.html", gin.H{
		"General_Fact": GeneralResult,
		"Highest_Fact": highestResult,
	})

}

// PostAnalysis Report
func postAnalysisReport(c *gin.Context) {

	c.HTML(http.StatusOK, "post.html", nil)

}

// Post Analysis
func postAnalysis(c *gin.Context) {

	postChoices := c.PostForm("post_choices")
	choice, _ := strconv.Atoi(postChoices)

	daysInput := c.PostForm("posting_days")
	postingDays, _ := strconv.Atoi(strings.TrimSpace(daysInput))

	var postresult string

	switch choice {
	case 1:
		postresult = "Extreme Privacy, Selective Disclosure\n Social Media Detachment, Reels watch\n High Real-World Tethering"
	case 2:
		postresult = "Minimalist personal, Carefully crafted identity\n Social media minimal user\n A stance completely independent of recognition"
	case 3, 4:

		if postingDays <= 7 {
			postresult = "\nHigh Social Media Dependency, Validation Seeking, \nContinuous Show-on Culture"
		} else if postingDays >= 8 && postingDays <= 45 {
			postresult = "\nDelayed-Gratification Mindset, High Digital Autonomy, \nZero Dopamine Dependency, Non-Conforming Presentation"
		} else {
			postresult = "\nHigh Milestone Orientation, Low Attention-Seeking, \nValues Memories Over Digital Validation, Shares Only Special Occasions"
		}

	default:
		postresult = "Invalid Option Chosen."
	}

	c.HTML(http.StatusOK, "post.html", gin.H{
		"Post_Fact": postresult,
	})

}

// Following Analsis Report
func followingAnalysisReport(c *gin.Context) {
	c.HTML(http.StatusOK, "follow.html", nil)
}

// Following Category
func (f FollowingCategory) CalculateInterest() string {

	if f.HasFollowed != "yes" || f.TotalFollowed == 0 {
		return "Less Interest"
	}

	categoryCount, _ := strconv.Atoi(strings.TrimSpace(f.CountInput))
	if categoryCount == 0 {
		return "Less Interest"
	}

	percentage := (float64(categoryCount) / float64(f.TotalFollowed)) * 100

	if percentage > 25 {
		return "More Interest"
	} else if percentage >= 10 && percentage <= 25 {
		return "Casual Interest"
	}
	return "Less Interest"
}

// Following Analysis
func followingAnalysis(c *gin.Context) {

	totalCountStr := c.PostForm("total_following")
	totalFollowing, _ := strconv.Atoi(strings.TrimSpace(totalCountStr))

	//Director Following Analysis
	directorAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_director"),
		CountInput:    c.PostForm("director_details"),
		TotalFollowed: totalFollowing,
	}
	directorResult := directorAnalysis.CalculateInterest()

	var directorPersona string
	switch directorResult {
	case "More Interest":
		directorPersona = "Cinema Connoisseur & Story-Driven Mindset. They don't just watch movies for entertainment; they analyze the craft, framing, and storytelling technique. High appreciation for creative vision."
	case "Casual Interest":
		directorPersona = "Balanced Entertainment Seeker. They appreciate good cinema and top-tier directors, but maintain a healthy real-world boundary without getting obsessed with the behind-the-scenes drama."
	default:
		directorPersona = "Surface-Level Consumer or Low Cinema Dependency. Movie directors don't influence their personal life or mindset. They prefer watching content casually without tracking who made it."
	}

	//Actor Following Analysis
	actorAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_actor"),
		CountInput:    c.PostForm("actor_details"),
		TotalFollowed: totalFollowing,
	}
	actorResult := actorAnalysis.CalculateInterest()

	var actorPersona string
	switch actorResult {
	case "More Interest":
		actorPersona = "High Fandom Alignment & Celebration Culture. Strongly attached to celebrity personas, high peer-group validation, and loves the larger-than-life theater aura."
	case "Casual Interest":
		actorPersona = "Casual Admirer. They enjoy standard star-studded commercial movies, but treat actors purely as entertainers rather than role models."
	default:
		actorPersona = "High Individuality & Zero Celebrity Obsession. They value real-life connections over reel-life stars. Zero interest in celebrity gossip or hero worship."
	}

	// 1. Music Directors Following Analysis
	musicDirAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_musicdirector"),
		CountInput:    c.PostForm("musicdirector_details"),
		TotalFollowed: totalFollowing,
	}
	musicDirResult := musicDirAnalysis.CalculateInterest()

	var musicDirPersona string
	switch musicDirResult {
	case "More Interest":
		musicDirPersona = "Acoustic Dependent & Mood Regulator. Music is the core driving force of their emotional state. They don't just listen to songs; they connect deeply with background scores, rhythm, and specific musical signatures. High appreciation for sound engineering."
	case "Casual Interest":
		musicDirPersona = "Aesthetic Listener. They enjoy good playlists, trendy tracks, and prominent movie albums to set a pleasant background environment, but music doesn't strictly dictate their psychological mood."
	default:
		musicDirPersona = "Passive Consumer. Music is just an occasional background element for them. They rarely track or show deep admiration toward the creators or composers behind the sound tracks."
	}

	// News Channels Following Analysis
	newsAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_newschannel"),
		CountInput:    c.PostForm("newschannel_details"),
		TotalFollowed: totalFollowing,
	}
	newsResult := newsAnalysis.CalculateInterest()

	var newsPersona string
	switch newsResult {
	case "More Interest":
		newsPersona = "Hyper-Aware Citizen & Opinion-Driven Mindset. Strongly connected to real-world events, politics, and social changes. They have a high need for structural awareness, but are also prone to digital exhaustion and anxiety from news consumption."
	case "Casual Interest":
		newsPersona = "Balanced Information Seeker. They prefer keeping track of critical major headlines to stay relevant in conversations, but they maintain a safe distance from toxic news debates and endless scrolling."
	default:
		newsPersona = "Digital Escapist or Reality Detached. They actively filter out political or stressful real-world updates from their social feed. They prefer using Instagram strictly for entertainment, personal peace, or pure dopamine."
	}

	// Technology Following Analysis
	techAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_tech"),
		CountInput:    c.PostForm("tech_details"),
		TotalFollowed: totalFollowing,
	}
	techResult := techAnalysis.CalculateInterest()

	var techPersona string
	switch techResult {
	case "More Interest":
		techPersona = "Future-Oriented & Innovation Enthusiast. Highly pragmatic mind fascinated by optimization, AI, gadgets, and system automation. They value productivity and constantly search for tools to upgrade their efficiency."
	case "Casual Interest":
		techPersona = "Pragmatic Consumer. They appreciate consumer tech updates, premium smartphones, or practical gadgets that directly add value to their daily lifestyle, but avoid deep-tech or development logic."
	default:
		techPersona = "Traditionalist or Low Tech-Dependency. They are highly satisfied with existing setups and prefer real-world organic interactions over artificial digital advancements and constant specification updates."
	}

	// Drawing Artist Following Analysis
	drawAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_draw"),
		CountInput:    c.PostForm("draw_details"),
		TotalFollowed: totalFollowing,
	}
	drawResult := drawAnalysis.CalculateInterest()

	var drawPersona string
	switch drawResult {
	case "More Interest":
		drawPersona = "Artistic Soul & Visual Patient. Highly values patience, abstract concepts, and raw creativity. They enjoy seeing ideas manifest into reality slowly."
	case "Casual Interest":
		drawPersona = "Creative Admirer. Appreciates beauty and standard sketches casually without tracking specific art theories."
	default:
		drawPersona = "Pragmatic Observer. Prefers concrete facts over abstract visual expressions."
	}

	//. Music Instrumental Artist Following Analysis
	musicInstruAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_musicinstru"),
		CountInput:    c.PostForm("musicinstru_details"),
		TotalFollowed: totalFollowing,
	}
	musicInstruResult := musicInstruAnalysis.CalculateInterest()

	var musicInstruPersona string
	switch musicInstruResult {
	case "More Interest":
		musicInstruPersona = "High Auditory Focus & Cognitive Calmness. They use wordless melodies to isolate thoughts, regulate anxiety, or maximize deep work productivity."
	case "Casual Interest":
		musicInstruPersona = "Ambient Listener. Uses acoustic tunes casually for setting a relaxed vibe during routines."
	default:
		musicInstruPersona = "Lyric Dependent. Prefers explicit verbal storytelling in songs over pure instrumental textures."
	}

	// Athletes or Sportsman Following Analysis
	sportsmanAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_sportsman"),
		CountInput:    c.PostForm("sportsman_details"),
		TotalFollowed: totalFollowing,
	}
	sportsmanResult := sportsmanAnalysis.CalculateInterest()

	var sportsmanPersona string
	switch sportsmanResult {
	case "More Interest":
		sportsmanPersona = "High Motivation Drive & Competitive Mindset. Values discipline, high energy, and strategic teamwork. Prone to strong tribal loyalty toward local icons."
	case "Casual Interest":
		sportsmanPersona = "Leisure Fan. Enjoys mainstream tournaments and matches out of general entertainment interests."
	default:
		sportsmanPersona = "Non-Competitive Nature. Fitness or field matches do not dictate their personal motivation models."
	}

	// Political Parties Following Analysis
	politicalPartyAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_politicalparty"),
		CountInput:    c.PostForm("politicalparty_details"),
		TotalFollowed: totalFollowing,
	}
	politicalPartyResult := politicalPartyAnalysis.CalculateInterest()

	var politicalPartyPersona string
	switch politicalPartyResult {
	case "More Interest":
		politicalPartyPersona = "Strong Ideological Alignment & System Tracker. Highly rigid opinions, values system administration, and shows deep protective loyalty to specific political movements."
	case "Casual Interest":
		politicalPartyPersona = "Social Watcher. Keeps an eye on major system structural shifts casually to stay socially informed."
	default:
		politicalPartyPersona = "Neutral Individualist. Prefers personal values over organized structural ideologies or campaigns."
	}

	// Political Influencers Following Analysis
	politicalInfluencerAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_politicalinfluencer"),
		CountInput:    c.PostForm("politicalinfluencer_details"),
		TotalFollowed: totalFollowing,
	}
	politicalInfluencerResult := politicalInfluencerAnalysis.CalculateInterest()

	var politicalInfluencerPersona string
	switch politicalInfluencerResult {
	case "More Interest":
		politicalInfluencerPersona = "Critical Debate Seeker & Rhetoric Analyst. Loves analyzing arguments, critical viewpoints, and narrative building. High tendency to debate real-world events."
	case "Casual Interest":
		politicalInfluencerPersona = "Conversational Seeker. Follows casual commentary to understand ongoing mainstream perspectives."
	default:
		politicalInfluencerPersona = "Peace Oriented. Actively filters out toxic verbal debates from their digital social bubble."
	}

	//. Poets or Quotes Following Analysis
	poetAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_poet"),
		CountInput:    c.PostForm("poet_details"),
		TotalFollowed: totalFollowing,
	}
	poetResult := poetAnalysis.CalculateInterest()

	var poetPersona string
	switch poetResult {
	case "More Interest":
		poetPersona = "Deep Emotional Resonance & Melancholic Romantic. Looks for deep verbal validation for their intricate feelings. Introverted and reflective soul."
	case "Casual Interest":
		poetPersona = "Relatable Reader. Appreciates beautiful expressions or aesthetic wordings occasionally."
	default:
		poetPersona = "Literal Thinker. Prefers direct, transparent prose communication rather than deep hidden metaphors."
	}

	//  Edits or Animation Following Analysis
	editAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_edit"),
		CountInput:    c.PostForm("edit_details"),
		TotalFollowed: totalFollowing,
	}
	editResult := editAnalysis.CalculateInterest()

	var editPersona string
	switch editResult {
	case "More Interest":
		editPersona = "Pop-Culture Hype Consumer & Escapist. Driven heavily by high visual stimulation, rapid cuts, fast tempos, and trendy video trends."
	case "Casual Interest":
		editPersona = "Visual Consumer. Appreciates well-edited status edits or creative clips casually."
	default:
		editPersona = "Organic Presentation Lover. Prefers raw, unedited footage over artificial video styling."
	}

	// Memes Following Analysis
	memeAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_meme"),
		CountInput:    c.PostForm("meme_details"),
		TotalFollowed: totalFollowing,
	}
	memeResult := memeAnalysis.CalculateInterest()

	var memePersona string
	switch memeResult {
	case "More Interest":
		memePersona = "High Coping via Humor & Relatability Dependent. Uses sarcasm as a defense mechanism to digest heavy life realities. Highly witty and quick-witted."
	case "Casual Interest":
		memePersona = "Casual Laugh Seeker. Uses memes purely to get a quick dopamine boost during boring intervals."
	default:
		memePersona = "Serious Observer. Prefers educational content or raw realities over sarcastic exaggerations."
	}

	// Religion Following Analysis
	religionAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_religion"),
		CountInput:    c.PostForm("religion_details"),
		TotalFollowed: totalFollowing,
	}
	religionResult := religionAnalysis.CalculateInterest()

	var religionPersona string
	switch religionResult {
	case "More Interest":
		religionPersona = "Faith Driven & Tradition Oriented. Relies heavily on moral rules, divine codes, and rituals for peace and structural life layout."
	case "Casual Interest":
		religionPersona = "Occasions Follower. Values standard cultural practices or general ethical wisdom casually."
	default:
		religionPersona = "Secular Individualist. Relies heavily on human ethics and logic rather than structural orthodox definitions."
	}

	// Beauty and Lifestyle Following Analysis
	beautyAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_beauty"),
		CountInput:    c.PostForm("beauty_details"),
		TotalFollowed: totalFollowing,
	}
	beautyResult := beautyAnalysis.CalculateInterest()

	var beautyPersona string
	switch beautyResult {
	case "More Interest":
		beautyPersona = "High Status Presentation & Aesthetic Focused. Highly invested in outward presentation, grooming, and modern material vibes."
	case "Casual Interest":
		beautyPersona = "Trendy Groomer. Checks current grooming hacks or styling tips casually for self-maintenance."
	default:
		beautyPersona = "Minimalist Persona. Focuses on inner utility over external aesthetic presentation trends."
	}

	// Other Countries or Languages Following Analysis
	langAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_lang"),
		CountInput:    c.PostForm("lang_details"),
		TotalFollowed: totalFollowing,
	}
	langResult := langAnalysis.CalculateInterest()

	var langPersona string
	switch langResult {
	case "More Interest":
		langPersona = "High Openness to Experience & Wanderlust Mindset. Fascinated by exotic cultures, linguistics, and cross-border boundaries. High novelty seeker."
	case "Casual Interest":
		langPersona = "Curious Spectator. Follows global travel media out of casual curiosity."
	default:
		langPersona = "Root Centered. Highly content with local culture and language bubbles without global search needs."
	}

	// History and Archeology Following Analysis
	historyAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_history"),
		CountInput:    c.PostForm("history_details"),
		TotalFollowed: totalFollowing,
	}
	historyResult := historyAnalysis.CalculateInterest()

	var historyPersona string
	switch historyResult {
	case "More Interest":
		historyPersona = "Wisdom Seeker & Root Conscious. Fascinated by legacy, ancient blueprints, and historical origins. Reflective and deeply logical thinker."
	case "Casual Interest":
		historyPersona = "Casual Heritage Admirer. Likes reading ancient trivia or king stories casually."
	default:
		historyPersona = "Future or Present Centered. Focuses heavily on active modern trends rather than tracking past records."
	}

	// Geography or Earth Science Following Analysis
	earthAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_earth"),
		CountInput:    c.PostForm("earth_details"),
		TotalFollowed: totalFollowing,
	}
	earthResult := earthAnalysis.CalculateInterest()

	var earthPersona string
	switch earthResult {
	case "More Interest":
		earthPersona = "Environmental Mindfulness & Explorer Essence. Loves map logic, climate sciences, and nature patterns. Highly empathetic toward ecology."
	case "Casual Interest":
		earthPersona = "Nature Consumer. Enjoys scrolling scenic landscapes or trivia lines out of stress-busting habits."
	default:
		earthPersona = "Urban Centered. Prefers standard synthetic city life patterns over structural earth mapping."
	}

	// Finance and Investment Following Analysis
	financeAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_finance"),
		CountInput:    c.PostForm("finance_details"),
		TotalFollowed: totalFollowing,
	}
	financeResult := financeAnalysis.CalculateInterest()

	var financePersona string
	switch financeResult {
	case "More Interest":
		financePersona = "Hyper-Focused Future Planner & Economic Logic. Highly ambitious, logical, and practical. Looks at connections and lifestyle through asset values and growth steps."
	case "Casual Interest":
		financePersona = "Savings Aware. Keeps track of tax basics or standard budget routines for fiscal stability."
	default:
		financePersona = "Organic Earner. Prone to living in the present without obsessive spreadsheet tracking or stock trading dependency."
	}

	// Socio-political Following Analysis
	socioAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_socio"),
		CountInput:    c.PostForm("socio_details"),
		TotalFollowed: totalFollowing,
	}
	socioResult := socioAnalysis.CalculateInterest()

	var socioPersona string
	switch socioResult {
	case "More Interest":
		socioPersona = "Empathy-Driven Activist & Progressive Individualist. Prone to deep righteous indignation. Highly sensitive toward humanitarian issues, civic equity, and reform."
	case "Casual Interest":
		socioPersona = "Empathetic Spectator. Expresses solidarity with major global social changes passively."
	default:
		socioPersona = "Personal Sovereignty Focus. Manages immediate real-world loops without getting involved in massive civic movements."
	}

	// Photography Following Analysis
	photoAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_photo"),
		CountInput:    c.PostForm("photo_details"),
		TotalFollowed: totalFollowing,
	}
	photoResult := photoAnalysis.CalculateInterest()

	var photoPersona string
	switch photoResult {
	case "More Interest":
		photoPersona = "Frame Analyst & Aesthetic Observer. Appreciates perspectives, light structures, framing setups, and captures micro moments deeply."
	case "Casual Interest":
		photoPersona = "Visual Admirer. Enjoys checking clean backgrounds or wall setups casually."
	default:
		photoPersona = "Raw Consumer. Focuses on content context rather than cinematic capture parameters."
	}

	// Commercial Brands Following Analysis
	brandAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_brand"),
		CountInput:    c.PostForm("brand_details"),
		TotalFollowed: totalFollowing,
	}
	brandResult := brandAnalysis.CalculateInterest()

	var brandPersona string
	switch brandResult {
	case "More Interest":
		brandPersona = "Consumerist Material Ambition & Premium Validation. Keeps consistent track of corporate identity releases, trend releases, and identity purchasing styles."
	case "Casual Interest":
		brandPersona = "Utility Buyer. Tracks standard corporate updates purely for buying discount coupons or functional releases."
	default:
		brandPersona = "Anti-Consumerist. Completely independent of luxury retail label validation loops."
	}

	// Fitness and Gym Following Analysis
	gymAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_gym"),
		CountInput:    c.PostForm("gym_details"),
		TotalFollowed: totalFollowing,
	}
	gymResult := gymAnalysis.CalculateInterest()

	var gymPersona string
	switch gymResult {
	case "More Interest":
		gymPersona = "High Discipline Master & Body Optimization Core. Highly rigid self-restraint parameters. Relies heavily on routine tracking and bodily goals."
	case "Casual Interest":
		gymPersona = "Health Aware. Exercises or checks nutritional parameters passably for maintaining energy."
	default:
		gymPersona = "Organic Lifestyle Vibe. Doesn't link mental happiness with weights or tracking numbers."
	}

	// Gaming and E-sports Following Analysis
	gameAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_game"),
		CountInput:    c.PostForm("game_details"),
		TotalFollowed: totalFollowing,
	}
	gameResult := gameAnalysis.CalculateInterest()

	var gamePersona string
	switch gameResult {
	case "More Interest":
		gamePersona = "Strategic Simulator & Dopamine Hunter. Enjoys fast problem-solving layouts, reflex gaming loops, and tactical thinking parameters."
	case "Casual Interest":
		gamePersona = "Recreational Player. Enjoys playing casual games with friends to bust stress during weekends."
	default:
		gamePersona = "Physical Domain Focus. Prefers active real-world mechanics over virtual execution interfaces."
	}

	// Culinary or Foodie Following Analysis
	foodAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_food"),
		CountInput:    c.PostForm("food_details"),
		TotalFollowed: totalFollowing,
	}
	foodResult := foodAnalysis.CalculateInterest()

	var foodPersona string
	switch foodResult {
	case "More Interest":
		foodPersona = "Sensorial Explorer & Comfort Consumer. Uses plating mechanics and flavor profiles as sensory relaxation. Highly adventurous with cafe menus."
	case "Casual Interest":
		foodPersona = "Weekend Explorer. Uses food maps passably to locate decent family restaurants."
	default:
		foodPersona = "Utility Eater. Treats food strictly as bodily fuel without culinary lifestyle tracking loops."
	}

	// Race Bike and Car Following Analysis
	carAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_car"),
		CountInput:    c.PostForm("car_details"),
		TotalFollowed: totalFollowing,
	}
	carResult := carAnalysis.CalculateInterest()

	var carPersona string
	switch carResult {
	case "More Interest":
		carPersona = "Thrill Seeker & High Autonomy Identity. Fascinated by raw power, modification logic, speed control, and off-road freedom templates."
	case "Casual Interest":
		carPersona = "Commute Utility Seeker. Keeps passive track of standard market pricing models for vehicle purchasing."
	default:
		carPersona = "Eco or Standard Commuter. Treats transport machinery strictly without dopamine attachments."
	}

	// Scientific Following Analysis
	scienceAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_science"),
		CountInput:    c.PostForm("science_details"),
		TotalFollowed: totalFollowing,
	}
	scienceResult := scienceAnalysis.CalculateInterest()

	var sciencePersona string
	switch scienceResult {
	case "More Interest":
		sciencePersona = "Analytical Skeptic & Fact Finder. Deeply structural and rational. Needs evidence-backed validation for everything. High curiosity index."
	case "Casual Interest":
		sciencePersona = "Trivia Lover. Appreciates cool physics experiments or space facts casually."
	default:
		sciencePersona = "Empathetic Intuitive. Relies on gut instincts and human patterns rather than systematic laboratory graphs."
	}

	// NGO Channels Following Analysis
	ngoAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_ngo"),
		CountInput:    c.PostForm("ngo_details"),
		TotalFollowed: totalFollowing,
	}
	ngoResult := ngoAnalysis.CalculateInterest()

	var ngoPersona string
	switch ngoResult {
	case "More Interest":
		ngoPersona = "Altruistic Visionary & Conservationist Core. Deep world empathy. High emotional sensitivity toward global safety, tribal survival, and wildlife protection."
	case "Casual Interest":
		ngoPersona = "Passive Well-wisher. Enjoys global exploration documentaries passively."
	default:
		ngoPersona = "Immediate Sphere Focus. Fixes immediate problems in front of them without tracking massive global trust layouts."
	}

	// Educational and Teaching Following Analysis (Nested)
	eduSub, _ := strconv.Atoi(c.PostForm("edu_type"))
	eduAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_edu"),
		SubChoice:     eduSub,
		CountInput:    c.PostForm("edu_details"),
		TotalFollowed: totalFollowing,
	}
	eduResult := eduAnalysis.CalculateInterest()

	var eduPersona string
	if eduResult == "Less Interest" {
		eduPersona = "Low Skill-Feed Dependency. Uses real-world courses or alternate mediums for learning instead of keeping track of education feeds."
	} else {
		switch eduSub {
		case 1:
			eduPersona = "Acoustic Apprentice. Intent on learning musical mechanics, audio structuring, or specific sound theory."
		case 2:
			eduPersona = "Logical Architecture Careerist. Focused on technical coding mastery, algorithms, system development, and logic optimization."
		case 3:
			eduPersona = "High-Stakes Goal Achiever. Prone to rigid study routines. Hyper-focused on structured tests, competition preparation, and systemic status jumps."
		default:
			eduPersona = "Productive Self-Grower. Active in expanding their professional technical space."
		}
	}

	// Video Bloggers Following Analysis (Nested)
	vlogSub, _ := strconv.Atoi(c.PostForm("vlog_type"))
	vlogAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_vlog"),
		SubChoice:     vlogSub,
		CountInput:    c.PostForm("vlog_details"),
		TotalFollowed: totalFollowing,
	}
	vlogResult := vlogAnalysis.CalculateInterest()

	var vlogPersona string
	if vlogResult == "Less Interest" {
		vlogPersona = "Direct Reality Preferee. Chooses personal organic living over tracking proxy human lifestyle vlogs."
	} else {
		switch vlogSub {
		case 1:
			vlogPersona = "Proxy Traveler & High Escapism Index. Dreams of borderless adventure, mapping global cultures from comfort zones."
		case 2:
			vlogPersona = "Individualist Admirer. Attracted to solo lifestyle survival dynamics, independent thought flows, and raw personality channels."
		case 3:
			vlogPersona = "Social Connection Seeker. Looks for proxy community warmth, shared laughter templates, and friendly hangout vibes."
		default:
			vlogPersona = "Casual Lifestyle Spectator. Consumes travel feeds for standard routine distraction."
		}
	}

	// Music Genres Following Analysis (Nested)
	musicSub, _ := strconv.Atoi(c.PostForm("music_type"))
	musicAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_music"),
		SubChoice:     musicSub,
		CountInput:    c.PostForm("music_details"),
		TotalFollowed: totalFollowing,
	}
	musicResult := musicAnalysis.CalculateInterest()

	var musicPersona string
	if musicResult == "Less Interest" {
		musicPersona = "Generic Acoustic Consumer. Plays whatever tracking radio suggests without specific underground genre bonding."
	} else {
		switch musicSub {
		case 1, 3: // Gen-Z, K-Pop
			musicPersona = "Trendy Identity Expressionist. Highly linked with global subcultures, performance styling, and active fandom loops."
		case 2, 4, 5: // Symphony, Directors, 90s
			musicPersona = "Classic Nostalgic Traditionalist. Values deep composition depth, rich instrumentation, and emotional sound staging."
		case 6, 7, 8: // Global Bands, Indie, Phonk
			musicPersona = "High Individualistic Rebel Mood. Rejects mainstream pop formulas. Searches for high-stimulation or raw independent underground frequency textures."
		default:
			musicPersona = "Atmospheric Identity Seeker. Attuned to sound tracks matching specific internal vibes."
		}
	}

	// Creative Craft and Hard Skills Following Analysis (Nested)
	craftsSub, _ := strconv.Atoi(c.PostForm("crafts_type"))
	craftsAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_crafts"),
		SubChoice:     craftsSub,
		CountInput:    c.PostForm("crafts_details"),
		TotalFollowed: totalFollowing,
	}
	craftsResult := craftsAnalysis.CalculateInterest()

	var craftsPersona string
	if craftsResult == "Less Interest" {
		craftsPersona = "Mainstream Content Consumer. Focuses on content context rather than physical/digital craftsmanship execution loops."
	} else {
		switch craftsSub {
		case 1:
			craftsPersona = "Real-World Tangible Builder. Deeply patient, respects hand execution, finds solace in raw physical shape production loops."
		case 2:
			craftsPersona = "Imagulative Thinker & Visual Storyteller. Loves character design parameters, rich color patterns, and independent conceptual illustration pools."
		case 3:
			craftsPersona = "Perspective Explorer. Tracks light parameters, camera angles, cinematic frame cuts, and capture workflows."
		default:
			craftsPersona = "Creative Builder. Values craftsmanship templates out of core interest metrics."
		}
	}

	// Ringtones and BGM Following Analysis (Nested)
	bgmSub, _ := strconv.Atoi(c.PostForm("bgm_type"))
	bgmAnalysis := FollowingCategory{
		HasFollowed:   c.PostForm("follow_bgm"),
		SubChoice:     bgmSub,
		CountInput:    c.PostForm("bgm_details"),
		TotalFollowed: totalFollowing,
	}
	bgmResult := bgmAnalysis.CalculateInterest()

	var bgmPersona string
	if bgmResult == "Less Interest" {
		bgmPersona = "Low Audio Tracking Dependency. Background textures or movie themes do not directly override their daily focus schemas."
	} else {
		switch bgmSub {
		case 1:
			bgmPersona = "Melancholic Nostalgia Seeker. Uses retro background scores to step away into sentimental movie moments."
		case 2:
			bgmPersona = "Introverted Aesthetic Mind. Uses loopable Lo-Fi textures to isolate overthinking patterns and regulate sensory inputs."
		case 3:
			bgmPersona = "Niche Pride Individualist. Actively hunts for raw underground frequency signatures completely independent of commercial tracks."
		default:
			bgmPersona = "Atmospheric Audio Consumer. Regulates background acoustics to set basic daily productivity comfort."
		}
	}

	c.HTML(http.StatusOK, "follow.html", gin.H{
		"Director_Result": directorResult, "Director_Persona": directorPersona,
		"Actor_Result": actorResult, "Actor_Persona": actorPersona,
		"MusicDir_Result": musicDirResult, "MusicDir_Persona": musicDirPersona,
		"News_Result": newsResult, "News_Persona": newsPersona,
		"Tech_Result": techResult, "Tech_Persona": techPersona,
		"Draw_Result": drawResult, "Draw_Persona": drawPersona,
		"MusicInstru_Result": musicInstruResult, "MusicInstru_Persona": musicInstruPersona,
		"Sportsman_Result": sportsmanResult, "Sportsman_Persona": sportsmanPersona,
		"PoliticalParty_Result": politicalPartyResult, "PoliticalParty_Persona": politicalPartyPersona,
		"PoliticalInfluencer_Result": politicalInfluencerResult, "PoliticalInfluencer_Persona": politicalInfluencerPersona,
		"Poet_Result": poetResult, "Poet_Persona": poetPersona,
		"Edit_Result": editResult, "Edit_Persona": editPersona,
		"Meme_Result": memeResult, "Meme_Persona": memePersona,
		"Religion_Result": religionResult, "Religion_Persona": religionPersona,
		"Beauty_Result": beautyResult, "Beauty_Persona": beautyPersona,
		"Lang_Result": langResult, "Lang_Persona": langPersona,
		"History_Result": historyResult, "History_Persona": historyPersona,
		"Earth_Result": earthResult, "Earth_Persona": earthPersona,
		"Finance_Result": financeResult, "Finance_Persona": financePersona,
		"Socio_Result": socioResult, "Socio_Persona": socioPersona,
		"Photo_Result": photoResult, "Photo_Persona": photoPersona,
		"Brand_Result": brandResult, "Brand_Persona": brandPersona,
		"Gym_Result": gymResult, "Gym_Persona": gymPersona,
		"Game_Result": gameResult, "Game_Persona": gamePersona,
		"Food_Result": foodResult, "Food_Persona": foodPersona,
		"Car_Result": carResult, "Car_Persona": carPersona,
		"Science_Result": scienceResult, "Science_Persona": sciencePersona,
		"Ngo_Result": ngoResult, "Ngo_Persona": ngoPersona,
		"Edu_Result": eduResult, "Edu_Persona": eduPersona,
		"Vlog_Result": vlogResult, "Vlog_Persona": vlogPersona,
		"Music_Result": musicResult, "Music_Persona": musicPersona,
		"Crafts_Result": craftsResult, "Crafts_Persona": craftsPersona,
		"Bgm_Result": bgmResult, "Bgm_Persona": bgmPersona,
	})

}
