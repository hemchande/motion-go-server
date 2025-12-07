# 🤖 Agentic AI Node Graph - Quick Reference

## Complete Agent System Overview

### 13 Specialized Agents Across 5 Levels

```
                    MASTER ORCHESTRATOR
                            │
        ┌───────────────────┼───────────────────┐
        │                   │                   │
   KNOWLEDGE            DATA              ANALYTICS
    AGENTS            AGENTS              AGENTS
        │                   │                   │
        │                   │                   │
    ┌───┴───┐           ┌───┴───┐          ┌───┴───┐
    │       │           │       │          │       │
   FIG    FineGym     User   Past      Class  ACL
  Rules   Taxonomy   Profile Sessions   ify   Risk
                              │
                         ┌────┴────┐
                         │         │
                      Video    Motion
                     Library    IQ
                              
                    ┌──────────┴──────────┐
                    │                     │
                Progress           Recommendation
                Tracking              Engine
```

---

## Agent Categories

### 🔵 Knowledge Agents (Read-Only Resources)
1. **FIG Rule Book Agent** - Gymnastics regulations and requirements
2. **FineGym Taxonomy Agent** - Classification hierarchy

### 🟢 Data Agents (MongoDB Access)
3. **User Profile Agent** - Athlete/coach information
4. **Past Sessions Agent** - Historical training data
5. **Video Library Agent** - Video storage and retrieval

### 🟠 Analytics Agents (Computation)
6. **Classification Agent** - Tree of Thought skill identification
7. **ACL Risk Agent** - Injury risk assessment
8. **Motion IQ Agent** - Movement quality analysis
9. **Biomechanics Agent** - Body mechanics analysis
10. **Performance Metrics Agent** - Precision, power, consistency

### 🟣 Specialized Agents (Advanced Analysis)
11. **Progress Tracking Agent** - Improvement over time
12. **Comparative Analysis Agent** - Session/athlete comparison
13. **Recommendation Engine Agent** - Personalized coaching

---

## Quick Access: What Each Agent Does

| Agent | Primary Function | Data Source | Example Query |
|-------|-----------------|-------------|---------------|
| **FIG Rule Book** | Rule lookup | PDF/JSON files | "What's the D-value of a double back?" |
| **FineGym Taxonomy** | Skill classification | Taxonomy tree | "What category is a flicflac?" |
| **User Profile** | Athlete info | MongoDB `users` | "What's this athlete's skill level?" |
| **Past Sessions** | History lookup | MongoDB `sessions` | "Show last 5 beam sessions" |
| **Video Library** | Video access | GridFS/Cloudflare | "Get video from session XYZ" |
| **Classification** | Skill detection | OpenAI + ToT | "What skills in this routine?" |
| **ACL Risk** | Injury risk | Analytics formulas | "What's the ACL risk score?" |
| **Motion IQ** | Quality score | Pose analysis | "Rate technique quality" |
| **Biomechanics** | Body mechanics | Joint angles | "Measure takeoff angle" |
| **Performance** | Metrics calc | Analytics | "Calculate precision score" |
| **Progress** | Trend analysis | Time series | "How much improved?" |
| **Comparative** | Comparison | Multi-session | "Compare to last week" |
| **Recommendation** | Suggestions | All agents | "What should I work on?" |

---

## MCP Tools Available (17 Total)

### MongoDB Server (10 tools)
```
✓ get_user_profile
✓ get_user_events
✓ get_injury_history
✓ get_session_history
✓ get_session_details
✓ compare_sessions
✓ get_recent_analytics
✓ get_acl_risk_analysis
✓ get_high_risk_frames
✓ get_acl_risk_trend
```

### API Server (7 tools)
```
✓ classify_video
✓ get_classification_results
✓ get_skill_timeline
✓ get_comprehensive_analytics
✓ get_per_frame_statistics
✓ get_video_url
✓ search_videos
```

---

## Example Multi-Agent Query

**Question**: *"How is my beam technique improving, and what should I focus on next?"*

### Agent Orchestration Flow

```
1. User Profile Agent
   ↓ get_user_profile(user_123)
   → Level: Elite, Events: [BB, FX], History: 2 years

2. Past Sessions Agent
   ↓ get_session_history(user_123, event="BB", limit=10)
   → 10 beam sessions from past 2 months

3. Classification Agent (Current Session)
   ↓ classify_video(current_video)
   → Skills: Split leap, Front aerial, Flicflac

4. ACL Risk Agent
   ↓ get_acl_risk_trend(user_123, 60 days)
   → Trend: Improving (-12 points over 60 days)

5. Progress Tracking Agent
   ↓ Analyze metrics over 10 sessions
   → Motion IQ: +8 points
   → Precision: +12 points
   → New skill: Front aerial (just mastered!)

6. FIG Rule Book Agent
   ↓ Get composition requirements for beam
   → Required: 1 dance, 1 acro series, 1 turn, 1 dismount

7. Recommendation Engine
   ↓ Synthesize all data
   → Focus: Landing mechanics (ACL risk area)
   → Next: Add layout stepout (progression)
   → Drills: Knee stability work
```

**Final Response**:
```
Your beam technique is improving significantly! Over the past 60 days:
- Motion IQ increased from 79 to 87
- ACL risk decreased from 47 to 35 (much safer!)
- You've mastered a new skill: Front aerial

Current session analysis:
- Detected skills: Split leap, Front aerial, Flicflac
- All skills meet FIG requirements ✓
- Form quality: Excellent (87/100)

Areas to focus on:
1. Landing mechanics (to further reduce ACL risk)
2. Knee alignment during flicflac

Recommended progression:
- Master current aerial → Add layout variation
- Work on: Single-leg stability drills

You're on track to add a layout stepout within 2-3 weeks!
```

---

## File Structure

```
gymnastics-go-server/
├── mcp-servers/
│   ├── mongodb-server.js       # MongoDB MCP server (10 tools)
│   ├── api-server.js           # API MCP server (7 tools)
│   ├── rulebook-server.js      # Rule book MCP server (coming soon)
│   ├── package.json            # Dependencies
│   └── README.md               # Setup instructions
│
├── AGENTIC_AI_ARCHITECTURE.md  # Complete architecture doc
├── AGENT_NODE_GRAPH_SUMMARY.md # This file
└── internal/services/
    └── classification_taxonomy.go  # Tree of Thought hierarchy
```

---

## Setup Checklist

### Prerequisites
- [ ] Go server running (port 5004)
- [ ] MongoDB accessible
- [ ] OpenAI API key configured
- [ ] Node.js installed for MCP servers

### Installation
- [ ] `cd mcp-servers && npm install`
- [ ] Configure `claude_desktop_config.json`
- [ ] Set environment variables
- [ ] Test each MCP server individually

### Testing
- [ ] Test User Profile Agent tools
- [ ] Test Past Sessions Agent tools
- [ ] Test ACL Risk Agent tools
- [ ] Test Classification Agent tools
- [ ] Test multi-agent orchestration

---

## Key Benefits

### For Agents
✅ **Domain Expertise**: Each agent specializes in one area  
✅ **Data Access**: Direct access to relevant data sources  
✅ **Tool Variety**: 17+ specialized tools available  
✅ **Scalability**: Easy to add new agents  

### For Users
✅ **Comprehensive Analysis**: Multi-perspective insights  
✅ **Context-Aware**: Agents share data for better results  
✅ **Personalized**: Recommendations based on full profile  
✅ **Trend Tracking**: Historical data informs suggestions  

### For Development
✅ **Modular**: Independent agent development  
✅ **Testable**: Each agent tested separately  
✅ **Maintainable**: Clear boundaries and responsibilities  
✅ **Extensible**: New agents don't break existing ones  

---

## Implementation Status

### ✅ Ready Now
- Go server with all endpoints
- Classification Agent (Tree of Thought)
- MongoDB structure
- MCP server code templates

### 🚧 To Implement
- Install MCP SDK dependencies
- Configure Claude Desktop
- Test agent communication
- Build Master Orchestrator

### 🔮 Future Enhancements
- Vector database for rule books
- Real-time streaming analytics
- Multi-athlete comparison
- Competition readiness scoring

---

**Your gymnastics system now has a complete agentic AI architecture design ready for implementation!** 🎯

**Files Created**:
- `AGENTIC_AI_ARCHITECTURE.md` (14 KB) - Complete architecture
- `mcp-servers/mongodb-server.js` - MongoDB MCP server (10 tools)
- `mcp-servers/api-server.js` - API MCP server (7 tools)
- `mcp-servers/package.json` - Dependencies
- `mcp-servers/README.md` - Setup guide
- `AGENT_NODE_GRAPH_SUMMARY.md` (This file) - Quick reference
























