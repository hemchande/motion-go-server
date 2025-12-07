# 🤖 Agentic AI Agent Builder - Node Graph Architecture

## Overview

A multi-agent system for comprehensive gymnastics analytics combining:
- Tree of Thought classification
- Rule book knowledge base
- Historical session data
- ACL risk analysis
- User profiling
- Performance tracking

---

## 🌐 Master Agent Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                     MASTER ORCHESTRATOR AGENT                            │
│                  (Coordinates all sub-agents)                            │
└─────────────────────────────────────────────────────────────────────────┘
                                    │
                    ┌───────────────┼───────────────┐
                    │               │               │
                    ▼               ▼               ▼
        ┌──────────────────┐ ┌──────────────┐ ┌─────────────────┐
        │  Knowledge       │ │   Data       │ │   Analytics     │
        │  Agents          │ │   Agents     │ │   Agents        │
        └──────────────────┘ └──────────────┘ └─────────────────┘
```

---

## 📚 Agent Node Graph (Detailed)

### Level 1: Master Orchestrator

```
┌─────────────────────────────────────────────────────────────────┐
│                    MASTER ORCHESTRATOR                          │
├─────────────────────────────────────────────────────────────────┤
│ Role: Coordinate all sub-agents, route requests, aggregate     │
│ Inputs: User query, video data, athlete ID                     │
│ Outputs: Comprehensive analysis combining all agent insights   │
│ MCP Tools:                                                      │
│   - agent_router: Route to appropriate sub-agents              │
│   - result_aggregator: Combine multi-agent results             │
│   - context_manager: Maintain conversation state               │
└─────────────────────────────────────────────────────────────────┘
```

---

### Level 2: Knowledge Agents (Read-Only Resources)

#### 1. FIG Rule Book Agent
```
┌─────────────────────────────────────────────────────────────────┐
│               FIG RULE BOOK KNOWLEDGE AGENT                     │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Query gymnastics code of points and regulations       │
│                                                                 │
│ Data Sources:                                                   │
│   📁 /gymnastics_rules/                                        │
│      ├── FIG_Code_of_Points_2024.pdf                           │
│      ├── balance_beam_elements.json                            │
│      ├── floor_exercise_elements.json                          │
│      ├── vault_elements.json                                   │
│      └── uneven_bars_elements.json                             │
│                                                                 │
│ MCP Tools:                                                      │
│   - semantic_search_rulebook: Vector search through rules      │
│   - get_element_definition: Retrieve specific element details  │
│   - get_difficulty_value: Get D-score for skill               │
│   - check_composition_requirements: Verify routine requirements│
│                                                                 │
│ Endpoints:                                                      │
│   GET /api/v1/rulebook/search                                  │
│   GET /api/v1/rulebook/element/:element_id                     │
│   GET /api/v1/rulebook/difficulty/:element_name                │
│                                                                 │
│ Example Queries:                                                │
│   "What is the difficulty value of a double salto?"            │
│   "What are composition requirements for beam?"                │
│   "Is a flicflac a required element?"                          │
└─────────────────────────────────────────────────────────────────┘
```

#### 2. FineGym Taxonomy Agent
```
┌─────────────────────────────────────────────────────────────────┐
│            FINEGYM CLASSIFICATION TAXONOMY AGENT                │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Provide hierarchical classification knowledge         │
│                                                                 │
│ Data Sources:                                                   │
│   📊 classification_taxonomy.go                                │
│   📊 FineGym dataset (99 classes)                              │
│                                                                 │
│ MCP Tools:                                                      │
│   - get_taxonomy_tree: Retrieve hierarchical structure         │
│   - classify_movement: Tree of Thought classification          │
│   - get_similar_skills: Find related techniques               │
│   - validate_classification: Check classification logic        │
│                                                                 │
│ Endpoints:                                                      │
│   GET /api/v1/taxonomy/tree                                    │
│   GET /api/v1/taxonomy/class/:class_id                         │
│   POST /api/v1/classify/video                                  │
│                                                                 │
│ Example Queries:                                                │
│   "What's the difference between Class 62 and 64?"             │
│   "Show me all balance beam dance elements"                    │
│   "What are the Level 3 movement types for tumbling?"          │
└─────────────────────────────────────────────────────────────────┘
```

---

### Level 3: Data Agents (MongoDB Access)

#### 3. User Profile Agent
```
┌─────────────────────────────────────────────────────────────────┐
│                   USER PROFILE AGENT                            │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Retrieve and manage athlete/coach profile data        │
│                                                                 │
│ MongoDB Collection: users                                       │
│   Schema:                                                       │
│   {                                                             │
│     user_id: string,                                            │
│     name: string,                                               │
│     role: "athlete" | "coach",                                  │
│     age: number,                                                │
│     level: "beginner" | "intermediate" | "advanced" | "elite", │
│     events: ["BB", "FX", "VT", "UB"],                          │
│     injury_history: [...],                                      │
│     goals: [...],                                               │
│     preferences: {...}                                          │
│   }                                                             │
│                                                                 │
│ MCP Tools:                                                      │
│   - get_user_profile: Retrieve complete user data              │
│   - get_user_events: Get athlete's event specializations       │
│   - get_injury_history: Retrieve injury records               │
│   - get_training_goals: Get current training objectives        │
│                                                                 │
│ Endpoints:                                                      │
│   GET /api/v1/users/:user_id                                   │
│   GET /api/v1/users/:user_id/events                            │
│   GET /api/v1/users/:user_id/injury-history                    │
│                                                                 │
│ Example Queries:                                                │
│   "What is athlete Sarah's skill level?"                       │
│   "Does this athlete have ACL injury history?"                 │
│   "What events does this athlete compete in?"                  │
└─────────────────────────────────────────────────────────────────┘
```

#### 4. Past Sessions Agent
```
┌─────────────────────────────────────────────────────────────────┐
│                  PAST SESSIONS AGENT                            │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Query historical training session data                │
│                                                                 │
│ MongoDB Collection: sessions                                    │
│   Schema:                                                       │
│   {                                                             │
│     session_id: string,                                         │
│     user_id: string,                                            │
│     date: datetime,                                             │
│     event: "BB" | "FX" | "VT" | "UB",                          │
│     video_id: string,                                           │
│     analytics: {                                                │
│       motion_iq: number,                                        │
│       acl_risk: number,                                         │
│       precision: number,                                        │
│       power: number                                             │
│     },                                                          │
│     classifications: [...],                                     │
│     per_frame_stats: [...]                                      │
│   }                                                             │
│                                                                 │
│ MCP Tools:                                                      │
│   - get_session_history: Retrieve past sessions for athlete    │
│   - get_session_analytics: Get detailed analytics for session  │
│   - compare_sessions: Compare multiple sessions                │
│   - get_progress_trend: Analyze improvement over time          │
│   - get_session_classifications: Get all detected skills       │
│                                                                 │
│ Endpoints:                                                      │
│   GET /api/v1/sessions?user_id={id}&limit=10                   │
│   GET /api/v1/getSession/:session_id                           │
│   GET /api/v1/sessions/compare                                 │
│   GET /api/v1/sessions/:session_id/analytics                   │
│                                                                 │
│ Example Queries:                                                │
│   "Show me athlete's last 5 beam sessions"                     │
│   "How has ACL risk changed over the past month?"              │
│   "Compare today's session with last week's performance"       │
│   "What skills were attempted in the last session?"            │
└─────────────────────────────────────────────────────────────────┘
```

#### 5. Video Library Agent
```
┌─────────────────────────────────────────────────────────────────┐
│                   VIDEO LIBRARY AGENT                           │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Access and retrieve stored video data                 │
│                                                                 │
│ MongoDB GridFS: videos                                          │
│   Metadata:                                                     │
│   {                                                             │
│     video_id: string,                                           │
│     athlete_name: string,                                       │
│     event: string,                                              │
│     upload_date: datetime,                                      │
│     duration: number,                                           │
│     cloudflare_video_id: string,                                │
│     analytics_processed: boolean                                │
│   }                                                             │
│                                                                 │
│ MCP Tools:                                                      │
│   - get_video_by_id: Retrieve video file                       │
│   - get_video_metadata: Get video information                  │
│   - search_videos: Find videos by criteria                     │
│   - get_video_stream_url: Get Cloudflare Stream URL            │
│                                                                 │
│ Endpoints:                                                      │
│   GET /api/v1/getVideo?video_id={id}                           │
│   GET /api/v1/videos/search                                    │
│   GET /stream/video/:video_id                                  │
│                                                                 │
│ Example Queries:                                                │
│   "Get the video from session XYZ"                             │
│   "Find all beam videos from last month"                       │
│   "Retrieve unprocessed videos for analysis"                   │
└─────────────────────────────────────────────────────────────────┘
```

---

### Level 4: Analytics Agents (Computation & Analysis)

#### 6. ACL Risk Analytics Agent
```
┌─────────────────────────────────────────────────────────────────┐
│                 ACL RISK ANALYTICS AGENT                        │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Analyze ACL injury risk from biomechanics             │
│                                                                 │
│ Inputs:                                                         │
│   - Per-frame pose data (MediaPipe landmarks)                  │
│   - Landing mechanics                                           │
│   - Knee valgus angles                                          │
│   - Hip-knee alignment                                          │
│                                                                 │
│ MCP Tools:                                                      │
│   - calculate_acl_risk: Compute risk score (0-100)             │
│   - analyze_landing_mechanics: Assess landing safety           │
│   - detect_valgus_collapse: Identify knee cave-in              │
│   - get_risk_factors: List specific risk contributors          │
│   - generate_recommendations: Provide corrective guidance      │
│                                                                 │
│ Endpoints:                                                      │
│   POST /api/v1/analytics/acl-risk                              │
│   GET /api/v1/sessions/:session_id/acl-analysis                │
│                                                                 │
│ Risk Calculation:                                               │
│   ACL_Risk = weighted_sum(                                      │
│     knee_valgus_angle * 0.35,                                   │
│     landing_force * 0.25,                                       │
│     hip_knee_alignment * 0.20,                                  │
│     landing_stability * 0.20                                    │
│   )                                                             │
│                                                                 │
│ Output:                                                         │
│   {                                                             │
│     acl_risk_score: 0-100,                                      │
│     risk_level: "low" | "moderate" | "high" | "critical",      │
│     risk_factors: [...],                                        │
│     frame_level_risks: [...],                                   │
│     recommendations: [...]                                      │
│   }                                                             │
│                                                                 │
│ Example Queries:                                                │
│   "What is the ACL risk for this landing?"                     │
│   "Show high-risk frames in this session"                      │
│   "What factors contribute to elevated ACL risk?"              │
└─────────────────────────────────────────────────────────────────┘
```

#### 7. Motion IQ Agent
```
┌─────────────────────────────────────────────────────────────────┐
│                    MOTION IQ AGENT                              │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Assess overall movement quality and technique         │
│                                                                 │
│ Inputs:                                                         │
│   - Pose landmark confidence                                    │
│   - Movement smoothness                                         │
│   - Body alignment                                              │
│   - Skill execution quality                                     │
│                                                                 │
│ MCP Tools:                                                      │
│   - calculate_motion_iq: Overall quality score (0-100)         │
│   - analyze_technique: Assess skill execution                  │
│   - detect_form_breaks: Identify technique errors              │
│   - measure_consistency: Frame-to-frame smoothness             │
│                                                                 │
│ Endpoints:                                                      │
│   POST /api/v1/analytics/motion-iq                             │
│   GET /api/v1/sessions/:session_id/technique-analysis          │
│                                                                 │
│ Example Queries:                                                │
│   "How is the athlete's overall technique quality?"            │
│   "What technique errors were detected?"                       │
│   "Rate the execution of this split leap"                      │
└─────────────────────────────────────────────────────────────────┘
```

#### 8. Classification Agent
```
┌─────────────────────────────────────────────────────────────────┐
│            TREE OF THOUGHT CLASSIFICATION AGENT                 │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Classify gymnastics actions using hierarchical AI     │
│                                                                 │
│ Hierarchy:                                                      │
│   Level 1: Event Type (VT, FX, BB, UB)                         │
│   Level 2: Category (dance, turn, tumbling)                    │
│   Level 3: Movement Type (salto, aerial, leap, etc.)           │
│   Level 4: Technical Details                                    │
│                                                                 │
│ MCP Tools:                                                      │
│   - classify_frames: Process video frames                      │
│   - get_skill_breakdown: List all detected skills              │
│   - get_skill_timeline: Temporal skill sequence                │
│   - validate_classification: Check consistency                 │
│                                                                 │
│ Endpoints:                                                      │
│   POST /api/v1/classify/video                                  │
│   POST /api/v1/classify/youtube                                │
│   GET /api/v1/classify/job/:job_id                             │
│                                                                 │
│ Example Queries:                                                │
│   "What skills were performed in this routine?"                │
│   "Classify this beam routine frame-by-frame"                  │
│   "What is the skill at frame 25?"                             │
└─────────────────────────────────────────────────────────────────┘
```

#### 9. Biomechanics Agent
```
┌─────────────────────────────────────────────────────────────────┐
│                  BIOMECHANICS ANALYSIS AGENT                    │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Analyze body mechanics and physics                    │
│                                                                 │
│ Inputs:                                                         │
│   - MediaPipe pose landmarks (33 points per frame)             │
│   - Joint angles                                                │
│   - Velocity vectors                                            │
│   - Center of mass                                              │
│                                                                 │
│ MCP Tools:                                                      │
│   - calculate_joint_angles: Knee, hip, shoulder angles         │
│   - analyze_takeoff: Takeoff mechanics and power               │
│   - analyze_landing: Landing mechanics and stability           │
│   - calculate_rotation_speed: Angular velocity                 │
│   - measure_height: Vertical displacement                      │
│                                                                 │
│ Endpoints:                                                      │
│   POST /api/v1/analytics/biomechanics                          │
│   GET /api/v1/sessions/:session_id/joint-angles                │
│                                                                 │
│ Example Queries:                                                │
│   "What was the takeoff angle for this vault?"                 │
│   "Measure the knee bend during landing"                       │
│   "Calculate rotation speed for this salto"                    │
└─────────────────────────────────────────────────────────────────┘
```

#### 10. Performance Metrics Agent
```
┌─────────────────────────────────────────────────────────────────┐
│               PERFORMANCE METRICS AGENT                         │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Calculate and track performance indicators            │
│                                                                 │
│ Metrics Calculated:                                             │
│   - Precision (body alignment, form accuracy)                  │
│   - Power (force generation, explosiveness)                    │
│   - Consistency (variation between attempts)                   │
│   - Difficulty (routine D-score estimation)                    │
│   - Execution (E-score estimation)                             │
│                                                                 │
│ MCP Tools:                                                      │
│   - calculate_precision: Measure form accuracy                 │
│   - calculate_power: Assess explosive strength                 │
│   - calculate_consistency: Variation analysis                  │
│   - estimate_d_score: Difficulty score calculation             │
│   - estimate_e_score: Execution score estimation               │
│                                                                 │
│ Endpoints:                                                      │
│   GET /api/v1/sessions/:session_id/metrics                     │
│   POST /api/v1/analytics/performance                           │
│                                                                 │
│ Example Queries:                                                │
│   "What is the precision score for this routine?"              │
│   "How powerful was this tumbling pass?"                       │
│   "Estimate the D-score for this routine"                      │
└─────────────────────────────────────────────────────────────────┘
```

---

### Level 5: Specialized Analysis Agents

#### 11. Progress Tracking Agent
```
┌─────────────────────────────────────────────────────────────────┐
│                PROGRESS TRACKING AGENT                          │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Track improvement over time                            │
│                                                                 │
│ Data Sources:                                                   │
│   - Historical session data (MongoDB)                           │
│   - Metric time series                                          │
│   - Skill progression logs                                      │
│                                                                 │
│ MCP Tools:                                                      │
│   - calculate_improvement_rate: Week/month/year trends         │
│   - identify_skill_mastery: Track skill learning curve         │
│   - detect_plateaus: Find stagnant periods                     │
│   - predict_readiness: Estimate skill readiness                │
│   - generate_progress_report: Comprehensive tracking           │
│                                                                 │
│ Endpoints:                                                      │
│   GET /api/v1/progress/:user_id                                │
│   GET /api/v1/progress/:user_id/trends                         │
│   POST /api/v1/progress/compare                                │
│                                                                 │
│ Example Queries:                                                │
│   "How has ACL risk improved over 3 months?"                   │
│   "Show progression on split leaps"                            │
│   "Is the athlete ready for double salto?"                     │
│   "Generate monthly progress report"                           │
└─────────────────────────────────────────────────────────────────┘
```

#### 12. Comparative Analysis Agent
```
┌─────────────────────────────────────────────────────────────────┐
│              COMPARATIVE ANALYSIS AGENT                         │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Compare sessions, athletes, or techniques             │
│                                                                 │
│ Comparison Types:                                               │
│   - Session vs Session (same athlete)                          │
│   - Athlete vs Athlete (peer comparison)                       │
│   - Athlete vs Elite (benchmarking)                            │
│   - Skill vs Ideal (technique comparison)                      │
│                                                                 │
│ MCP Tools:                                                      │
│   - compare_two_sessions: Side-by-side comparison              │
│   - benchmark_against_elite: Compare to pro athletes           │
│   - identify_differences: Highlight variations                 │
│   - suggest_improvements: Actionable feedback                  │
│                                                                 │
│ Endpoints:                                                      │
│   POST /api/v1/analytics/compare                               │
│   GET /api/v1/benchmark/:session_id                            │
│                                                                 │
│ Example Queries:                                                │
│   "Compare this session with the athlete's best performance"   │
│   "How does this compare to elite-level technique?"            │
│   "What's different between attempt 1 and attempt 2?"          │
└─────────────────────────────────────────────────────────────────┘
```

#### 13. Recommendation Engine Agent
```
┌─────────────────────────────────────────────────────────────────┐
│              RECOMMENDATION ENGINE AGENT                        │
├─────────────────────────────────────────────────────────────────┤
│ Purpose: Generate personalized coaching recommendations        │
│                                                                 │
│ Input Synthesis:                                                │
│   - Current performance (from analytics agents)                │
│   - Historical data (from past sessions agent)                 │
│   - User profile (from user profile agent)                     │
│   - Rule book knowledge (from FIG agent)                       │
│   - Risk assessment (from ACL risk agent)                      │
│                                                                 │
│ MCP Tools:                                                      │
│   - generate_training_plan: Create personalized program        │
│   - suggest_skill_progression: Next skills to learn            │
│   - identify_weaknesses: Find areas for improvement            │
│   - recommend_drills: Specific exercises                       │
│   - adjust_for_injury: Safe progression considering history    │
│                                                                 │
│ Endpoints:                                                      │
│   POST /api/v1/recommendations/generate                        │
│   GET /api/v1/recommendations/:user_id                         │
│                                                                 │
│ Example Output:                                                 │
│   {                                                             │
│     focus_areas: ["landing mechanics", "knee alignment"],      │
│     skill_progression: ["master front aerial → add twist"],    │
│     drills: ["knee stability exercises", "landing practice"],  │
│     safety_notes: ["Monitor ACL risk during landings"],        │
│     timeline: "2-4 weeks to master current progression"        │
│   }                                                             │
│                                                                 │
│ Example Queries:                                                │
│   "What should this athlete work on next?"                     │
│   "Generate a training plan for beam improvement"              │
│   "What drills will reduce ACL risk?"                          │
└─────────────────────────────────────────────────────────────────┘
```

---

## 🔄 Complete Agent Interaction Flow

### Example Use Case: "Analyze My Beam Routine"

```
User Query: "Analyze my beam routine and tell me how to improve"
                                │
                                ▼
                    ┌───────────────────────┐
                    │  MASTER ORCHESTRATOR  │
                    └───────────────────────┘
                                │
                    ┌───────────┼───────────┐
                    │           │           │
                    ▼           ▼           ▼
        ┌─────────────────┐ ┌─────────────┐ ┌──────────────┐
        │ Classification  │ │ User Profile│ │ Past Sessions│
        │ Agent           │ │ Agent       │ │ Agent        │
        └─────────────────┘ └─────────────┘ └──────────────┘
                │                   │               │
                │                   │               │
        "3 skills detected" "Level: Elite"   "10 past sessions"
                │                   │               │
                └───────────┬───────┴───────────────┘
                            ▼
                ┌───────────────────────┐
                │  ACL Risk Agent       │
                │  Biomechanics Agent   │
                │  Motion IQ Agent      │
                └───────────────────────┘
                            │
                "ACL Risk: 35 (moderate)"
                "Motion IQ: 87 (excellent)"
                "3 form corrections needed"
                            │
                            ▼
                ┌───────────────────────┐
                │ FIG Rule Book Agent   │
                │ (for skill validation)│
                └───────────────────────┘
                            │
                "Split leap meets L2 requirement"
                "Flicflac - proper execution"
                            │
                            ▼
                ┌───────────────────────┐
                │ Recommendation Agent  │
                └───────────────────────┘
                            │
                "Focus on: landing mechanics"
                "Progress to: layout stepout"
                "Drills: knee stability work"
                            │
                            ▼
                ┌───────────────────────┐
                │  Master Orchestrator  │
                │  (Aggregates Results) │
                └───────────────────────┘
                            │
                            ▼
                    Comprehensive Report
                    to User
```

---

## 🔌 MCP Server Architecture

### MongoDB MCP Server Configuration

```typescript
// mcp-server-mongodb.ts

import { MCPServer } from '@modelcontextprotocol/sdk';
import { MongoClient } from 'mongodb';

const server = new MCPServer({
  name: 'gymnastics-mongodb-server',
  version: '1.0.0'
});

// Register tools for each agent

// User Profile Agent Tools
server.registerTool({
  name: 'get_user_profile',
  description: 'Retrieve athlete or coach profile from MongoDB',
  parameters: {
    user_id: { type: 'string', required: true }
  },
  handler: async ({ user_id }) => {
    const db = await mongoClient.db('gymnastics_analytics');
    const user = await db.collection('users').findOne({ user_id });
    return user;
  }
});

server.registerTool({
  name: 'get_injury_history',
  description: 'Get athlete injury history for risk assessment',
  parameters: {
    user_id: { type: 'string', required: true }
  },
  handler: async ({ user_id }) => {
    const db = await mongoClient.db('gymnastics_analytics');
    const user = await db.collection('users').findOne({ user_id });
    return user?.injury_history || [];
  }
});

// Past Sessions Agent Tools
server.registerTool({
  name: 'get_session_history',
  description: 'Retrieve past training sessions for an athlete',
  parameters: {
    user_id: { type: 'string', required: true },
    limit: { type: 'number', default: 10 },
    event: { type: 'string', optional: true }
  },
  handler: async ({ user_id, limit, event }) => {
    const db = await mongoClient.db('gymnastics_analytics');
    const query = { user_id };
    if (event) query.event = event;
    
    const sessions = await db.collection('sessions')
      .find(query)
      .sort({ date: -1 })
      .limit(limit)
      .toArray();
    
    return sessions;
  }
});

server.registerTool({
  name: 'get_session_analytics',
  description: 'Get detailed analytics for a specific session',
  parameters: {
    session_id: { type: 'string', required: true }
  },
  handler: async ({ session_id }) => {
    const db = await mongoClient.db('gymnastics_analytics');
    const session = await db.collection('sessions').findOne({ session_id });
    return session?.analytics || {};
  }
});

server.registerTool({
  name: 'compare_sessions',
  description: 'Compare metrics between two sessions',
  parameters: {
    session_id_1: { type: 'string', required: true },
    session_id_2: { type: 'string', required: true }
  },
  handler: async ({ session_id_1, session_id_2 }) => {
    const db = await mongoClient.db('gymnastics_analytics');
    const [s1, s2] = await Promise.all([
      db.collection('sessions').findOne({ session_id: session_id_1 }),
      db.collection('sessions').findOne({ session_id: session_id_2 })
    ]);
    
    return {
      session_1: s1?.analytics,
      session_2: s2?.analytics,
      improvements: calculateImprovements(s1, s2)
    };
  }
});

// ACL Risk Agent Tools
server.registerTool({
  name: 'get_acl_risk_analysis',
  description: 'Get ACL risk analysis for a session',
  parameters: {
    session_id: { type: 'string', required: true }
  },
  handler: async ({ session_id }) => {
    const db = await mongoClient.db('gymnastics_analytics');
    const session = await db.collection('sessions').findOne({ session_id });
    
    return {
      acl_risk_score: session?.analytics?.acl_risk,
      risk_level: categorizeRisk(session?.analytics?.acl_risk),
      high_risk_frames: session?.per_frame_stats?.filter(f => f.acl_risk > 60)
    };
  }
});

// And more tools for other agents...
```

---

## 🌐 Complete Node Graph Visualization

```
                    ┌──────────────────────────────┐
                    │   USER INTERFACE / CHAT      │
                    │   "Analyze my beam routine"  │
                    └──────────────────────────────┘
                                  │
                                  ▼
        ╔═══════════════════════════════════════════════════╗
        ║         MASTER ORCHESTRATOR AGENT                 ║
        ║  - Routes queries to appropriate agents           ║
        ║  - Aggregates multi-agent responses               ║
        ║  - Maintains conversation context                 ║
        ╚═══════════════════════════════════════════════════╝
                                  │
        ┌─────────────────────────┼─────────────────────────┐
        │                         │                         │
        ▼                         ▼                         ▼
┌──────────────────┐    ┌──────────────────┐    ┌──────────────────┐
│ KNOWLEDGE AGENTS │    │   DATA AGENTS    │    │ ANALYTICS AGENTS │
└──────────────────┘    └──────────────────┘    └──────────────────┘
        │                         │                         │
        │                         │                         │
        ▼                         ▼                         ▼

┌──────────────┐        ┌──────────────┐        ┌──────────────┐
│ FIG Rulebook │        │ User Profile │        │ Classification│
│ Agent        │        │ Agent        │        │ Agent         │
│              │        │              │        │               │
│ 📁 PDFs      │        │ 🗄️ MongoDB   │        │ 🤖 OpenAI API │
│ 📄 JSONs     │        │    users     │        │ 🌳 ToT Prompt │
└──────────────┘        └──────────────┘        └──────────────┘
                                │
                                ▼
                        ┌──────────────┐        ┌──────────────┐
                        │ Past Sessions│        │ ACL Risk     │
                        │ Agent        │        │ Agent        │
                        │              │        │              │
                        │ 🗄️ MongoDB   │        │ 📊 Analytics │
                        │   sessions   │        │ 🧮 Formulas  │
                        └──────────────┘        └──────────────┘
                                │
                                ▼
                        ┌──────────────┐        ┌──────────────┐
                        │ Video Library│        │ Motion IQ    │
                        │ Agent        │        │ Agent        │
                        │              │        │              │
                        │ 🗄️ GridFS    │        │ 📊 Quality   │
                        │ ☁️ Cloudflare│        │ 🎯 Precision │
                        └──────────────┘        └──────────────┘
                                │
                                ▼
                                            ┌──────────────┐
                                            │ Biomechanics │
                                            │ Agent        │
                                            │              │
                                            │ 🦴 Angles    │
                                            │ 📏 Distances │
                                            └──────────────┘
                                │
                                ▼
                        ┌──────────────┐        ┌──────────────┐
                        │ Performance  │        │ Progress     │
                        │ Metrics Agent│        │ Tracking     │
                        │              │        │ Agent        │
                        │ 💪 Power     │        │ 📈 Trends    │
                        │ 🎯 Precision │        │ 📊 Growth    │
                        └──────────────┘        └──────────────┘
                                │
                                ▼
                        ┌──────────────┐        ┌──────────────┐
                        │ Comparative  │        │Recommendation│
                        │ Analysis     │        │ Engine       │
                        │ Agent        │        │ Agent        │
                        │              │        │              │
                        │ ⚖️ Compare   │        │ 💡 Suggest   │
                        │ 📊 Benchmark │        │ 🎓 Guide     │
                        └──────────────┘        └──────────────┘
                                │                         │
                                └──────────┬──────────────┘
                                           ▼
                        ┌────────────────────────────────┐
                        │   AGGREGATION & SYNTHESIS      │
                        │   (Master Orchestrator)        │
                        └────────────────────────────────┘
                                           │
                                           ▼
                        ┌────────────────────────────────┐
                        │  COMPREHENSIVE RESPONSE TO USER│
                        │  - Video analysis              │
                        │  - Skill classifications       │
                        │  - Risk assessment             │
                        │  - Progress tracking           │
                        │  - Personalized recommendations│
                        └────────────────────────────────┘
```

---

## 🛠️ Implementation Architecture

### Go Server Endpoints (All Agents Access)

```go
// gymnastics-go-server/cmd/server/main.go

// Video & Classification
POST   /api/v1/uploadVideo
POST   /api/v1/classify/video
POST   /api/v1/classify/youtube
GET    /api/v1/classify/job/:job_id

// Sessions
GET    /api/v1/getSessions?user_id={id}
GET    /api/v1/getSession/:session_id
GET    /api/v1/getPerFrameStatistics?session_id={id}

// Analytics
POST   /api/v1/analytics/acl-risk
POST   /api/v1/analytics/motion-iq
POST   /api/v1/analytics/biomechanics
GET    /api/v1/analytics/comprehensive/:session_id

// Progress
GET    /api/v1/progress/:user_id
GET    /api/v1/progress/:user_id/trends
POST   /api/v1/progress/compare

// Recommendations
POST   /api/v1/recommendations/generate
GET    /api/v1/recommendations/:user_id

// Rule Book
GET    /api/v1/rulebook/search?query={q}
GET    /api/v1/rulebook/element/:element_id
GET    /api/v1/rulebook/difficulty/:element_name
```

### MCP Server Configuration

```json
{
  "mcpServers": {
    "gymnastics-mongodb": {
      "command": "node",
      "args": ["mcp-server-mongodb.js"],
      "env": {
        "MONGODB_URI": "mongodb+srv://...",
        "MONGODB_DATABASE": "gymnastics_analytics"
      }
    },
    "gymnastics-api": {
      "command": "node",
      "args": ["mcp-server-api.js"],
      "env": {
        "API_BASE_URL": "http://localhost:5004/api/v1"
      }
    },
    "gymnastics-rulebook": {
      "command": "node",
      "args": ["mcp-server-rulebook.js"],
      "env": {
        "RULEBOOK_PATH": "/path/to/gymnastics_rules/"
      }
    }
  }
}
```

---

## 💬 Example Agent Conversations

### Example 1: Comprehensive Analysis Request

**User**: "Analyze my beam routine and compare it to my previous session"

**Master Orchestrator** initiates parallel queries:

```
┌─ Classification Agent ───────────────────────────────────────┐
│ Query: "What skills were performed in this video?"           │
│ Response:                                                     │
│   - Split leap forward (frames 4-6)                          │
│   - Front aerial (frames 13-17)                              │
│   - Flicflac (frames 21-30)                                  │
└───────────────────────────────────────────────────────────────┘

┌─ Past Sessions Agent ────────────────────────────────────────┐
│ Query: "Get athlete's last beam session"                     │
│ Response:                                                     │
│   Session ID: session_xyz                                     │
│   Date: Oct 10, 2025                                          │
│   Skills: Split leap, Aerial walkover, Salto                 │
│   ACL Risk: 42                                                │
└───────────────────────────────────────────────────────────────┘

┌─ ACL Risk Agent ─────────────────────────────────────────────┐
│ Query: "Calculate ACL risk for current session"              │
│ Response:                                                     │
│   Current ACL Risk: 35                                        │
│   Risk Level: Moderate                                        │
│   High-risk frames: 3 (frames 23, 28, 30)                    │
│   Improvement: -7 points from last session ✓                 │
└───────────────────────────────────────────────────────────────┘

┌─ Biomechanics Agent ─────────────────────────────────────────┐
│ Query: "Analyze landing mechanics"                           │
│ Response:                                                     │
│   Avg knee angle: 145° (good)                                │
│   Knee valgus detected: 2 instances                          │
│   Landing stability: 82/100                                  │
└───────────────────────────────────────────────────────────────┘

┌─ Recommendation Agent ───────────────────────────────────────┐
│ Query: "Generate improvement recommendations"                │
│ Input: All above agent responses                             │
│ Response:                                                     │
│   Focus Areas:                                                │
│   1. Strengthen knee alignment during landings               │
│   2. Practice front aerial with better leg extension         │
│                                                               │
│   Next Progression:                                           │
│   - Master current aerial → Add layout variation             │
│                                                               │
│   Drills:                                                     │
│   - Single-leg stability work                                │
│   - Landing technique refinement                             │
└───────────────────────────────────────────────────────────────┘
```

**Master Orchestrator** aggregates into final response:

```markdown
# Beam Routine Analysis - Oct 16, 2025

## Skills Detected (Tree of Thought Classification)
✅ Split Leap Forward (frames 4-6)
✅ Front Aerial Walkover (frames 13-17) 
✅ Flicflac (frames 21-30)

## Performance Metrics
- Motion IQ: 87/100 (Excellent)
- ACL Risk: 35/100 (Moderate) - Improved from 42!
- Precision: 84/100 (Very Good)
- Power: 78/100 (Good)

## Comparison to Last Session (Oct 10)
✓ ACL Risk improved by 7 points
✓ Added front aerial (new skill!)
✓ Landing stability up 5%

## Recommendations
Focus on:
1. Knee alignment during flicflac landings
2. Front aerial leg extension

Next progression: Layout stepout

Drills: Knee stability, landing technique
```

---

### Example 2: Rule Book Query Integration

**User**: "What's the difficulty value of the aerial cartwheel I just did?"

**Agent Flow**:

```
Master Orchestrator
    │
    ├─→ Classification Agent: "Which skill at frames 13-17?"
    │   Response: "bb_free_aerial_cartwheel (Class 62)"
    │
    └─→ FIG Rule Book Agent: "What's D-value for aerial cartwheel on beam?"
        Response: "D-value: 0.5 (C-level skill)"
        
Final Response:
"Your aerial cartwheel has a difficulty value of 0.5 (C-level skill).
This is a mid-range difficulty element on beam."
```

---

## 📊 Data Flow Architecture

### MongoDB Collections & Agent Access

```
MongoDB: gymnastics_analytics
│
├── users (User Profile Agent)
│   ├── Athlete profiles
│   ├── Coach information
│   └── Preferences & goals
│
├── sessions (Past Sessions Agent)
│   ├── Training session records
│   ├── Analytics snapshots
│   └── Video references
│
├── videos (GridFS) (Video Library Agent)
│   ├── Raw video files
│   ├── Processed videos
│   └── Cloudflare Stream IDs
│
├── analytics (Performance Metrics Agent)
│   ├── Per-session metrics
│   ├── Per-frame statistics
│   └── Aggregated scores
│
├── classifications (Classification Agent)
│   ├── Frame-by-frame results
│   ├── Skill timelines
│   └── Taxonomy mappings
│
└── progress_tracking (Progress Tracking Agent)
    ├── Metric time series
    ├── Skill progression logs
    └── Improvement trends
```

---

## 🔧 Agent Communication Protocol

### Inter-Agent Message Format

```typescript
interface AgentMessage {
  from_agent: string;
  to_agent: string;
  message_type: "query" | "response" | "notification";
  timestamp: string;
  payload: {
    query?: string;
    data?: any;
    context?: any;
  };
  requires_response: boolean;
}

// Example
{
  from_agent: "master_orchestrator",
  to_agent: "past_sessions_agent",
  message_type: "query",
  timestamp: "2025-10-16T21:30:00Z",
  payload: {
    query: "Get last 5 sessions for user_123 on balance beam",
    context: {
      user_id: "user_123",
      current_session_id: "session_456"
    }
  },
  requires_response: true
}
```

---

## 🚀 Deployment Architecture

### Agent Deployment Options

```
Option 1: Single Process (Current)
┌────────────────────────────────────┐
│     Go Server (Port 5004)          │
│  - All endpoints in one process    │
│  - Agents call internal functions  │
│  - MCP server for external access  │
└────────────────────────────────────┘

Option 2: Microservices
┌────────────┐  ┌────────────┐  ┌────────────┐
│Classification│  │   ACL Risk │  │  Progress  │
│   Service    │  │   Service  │  │  Service   │
│   :5001      │  │   :5002    │  │   :5003    │
└────────────┘  └────────────┘  └────────────┘
        │              │              │
        └──────────────┼──────────────┘
                       ▼
            ┌──────────────────┐
            │  API Gateway     │
            │  (Orchestrator)  │
            │     :5000        │
            └──────────────────┘

Option 3: Serverless Functions
┌──────────────────────────────────────┐
│  AWS Lambda / Cloud Functions        │
│  - Each agent as separate function   │
│  - Event-driven activation           │
│  - Auto-scaling                      │
└──────────────────────────────────────┘
```

---

## 📝 Implementation Roadmap

### Phase 1: Core Agents (Completed ✅)
- [x] Classification Agent (Tree of Thought)
- [x] Basic video processing
- [x] Session storage

### Phase 2: Analytics Agents (Partially Complete)
- [x] ACL Risk Agent (exists in Python)
- [x] Motion IQ Agent (exists in Python)
- [ ] Biomechanics Agent (enhance)
- [ ] Performance Metrics Agent (standardize)

### Phase 3: Data Agents
- [ ] User Profile Agent (MCP server)
- [ ] Past Sessions Agent (MCP server)
- [ ] Video Library Agent (MCP server)

### Phase 4: Knowledge Agents
- [ ] FIG Rule Book Agent (vector DB + MCP)
- [ ] FineGym Taxonomy Agent (enhance existing)

### Phase 5: Advanced Agents
- [ ] Progress Tracking Agent
- [ ] Comparative Analysis Agent
- [ ] Recommendation Engine Agent

### Phase 6: Orchestration
- [ ] Master Orchestrator implementation
- [ ] Inter-agent communication protocol
- [ ] Context management
- [ ] Result aggregation

---

## 🎯 Next Steps for Implementation

### Immediate (Week 1)
1. Create MCP server for MongoDB access
2. Define agent tool schemas
3. Implement User Profile Agent
4. Implement Past Sessions Agent

### Short-term (Month 1)
5. Build FIG Rule Book vector database
6. Implement Rule Book Agent
7. Create Master Orchestrator framework
8. Test multi-agent queries

### Medium-term (Month 2-3)
9. Implement Progress Tracking Agent
10. Build Recommendation Engine
11. Add Comparative Analysis
12. Full integration testing

---

**This node graph would enable queries like**:
- "How am I improving compared to last month, and what should I focus on based on FIG requirements?"
- "Is my ACL risk decreasing, and which skills need the most attention?"
- "Compare my beam routine to elite-level performance and suggest a training plan"

All coordinated through the Master Orchestrator, with each agent specializing in its domain! 🤖

---

**Date**: October 16, 2025  
**Status**: Architecture Designed  
**Ready for**: Phased implementation
























