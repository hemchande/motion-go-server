# MCP Servers for Gymnastics Analytics

## Overview

Model Context Protocol (MCP) servers that enable AI agents to access gymnastics analytics data and services.

## Servers

### 1. MongoDB Server (`mongodb-server.js`)
**Purpose**: Access MongoDB database for user profiles, sessions, and analytics

**Tools Provided**:
- **User Profile Agent** (3 tools):
  - `get_user_profile` - Get athlete/coach profile
  - `get_user_events` - Get athlete's events
  - `get_injury_history` - Get injury records

- **Past Sessions Agent** (4 tools):
  - `get_session_history` - Retrieve past sessions
  - `get_session_details` - Get specific session
  - `compare_sessions` - Compare two sessions
  - `get_recent_analytics` - Get trends

- **ACL Risk Agent** (3 tools):
  - `get_acl_risk_analysis` - Get ACL risk for session
  - `get_high_risk_frames` - Find dangerous frames
  - `get_acl_risk_trend` - Track risk over time

**Total**: 10 tools

### 2. API Server (`api-server.js`)
**Purpose**: Access Go server endpoints for classification and analytics

**Tools Provided**:
- **Classification Agent** (3 tools):
  - `classify_video` - Submit video for classification
  - `get_classification_results` - Get classification job results
  - `get_skill_timeline` - Get temporal skill sequence

- **Analytics Agent** (2 tools):
  - `get_comprehensive_analytics` - All metrics for session
  - `get_per_frame_statistics` - Frame-by-frame data

- **Video Library Agent** (2 tools):
  - `get_video_url` - Get video streaming URL
  - `search_videos` - Find videos by criteria

**Total**: 7 tools

### 3. Rule Book Server (`rulebook-server.js`) - Coming Soon
**Purpose**: Semantic search through FIG Code of Points

**Planned Tools**:
- `search_rulebook` - Vector search through rules
- `get_element_definition` - Get skill definitions
- `get_difficulty_value` - Get D-score
- `check_composition_requirements` - Verify requirements

---

## Installation

```bash
cd mcp-servers
npm install
```

---

## Configuration

### Claude Desktop Config

Add to `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "gymnastics-mongodb": {
      "command": "node",
      "args": ["/Users/eishahemchand/meshTest/gymnastics-go-server/mcp-servers/mongodb-server.js"],
      "env": {
        "MONGODB_URI": "mongodb+srv://user:pass@cluster.mongodb.net/",
        "MONGODB_DATABASE": "gymnastics_analytics"
      }
    },
    "gymnastics-api": {
      "command": "node",
      "args": ["/Users/eishahemchand/meshTest/gymnastics-go-server/mcp-servers/api-server.js"],
      "env": {
        "API_BASE_URL": "http://localhost:5004/api/v1"
      }
    }
  }
}
```

---

## Usage in AI Agents

### Example 1: User Profile Agent

```
Agent: "Get me information about user_123"

MCP Tool Call:
{
  "tool": "get_user_profile",
  "arguments": {
    "user_id": "user_123"
  }
}

Response:
{
  "user_id": "user_123",
  "name": "Sarah Johnson",
  "role": "athlete",
  "age": 16,
  "level": "elite",
  "events": ["BB", "FX"],
  "injury_history": [
    {
      "date": "2024-03-15",
      "type": "ankle_sprain",
      "severity": "minor"
    }
  ],
  "goals": ["Qualify for nationals", "Master double back"]
}
```

### Example 2: Past Sessions Agent

```
Agent: "Show me athlete's last 5 beam sessions"

MCP Tool Call:
{
  "tool": "get_session_history",
  "arguments": {
    "user_id": "user_123",
    "event": "BB",
    "limit": 5
  }
}

Response:
[
  {
    "session_id": "session_001",
    "date": "2025-10-16",
    "event": "BB",
    "analytics": {
      "motion_iq": 87,
      "acl_risk": 35,
      "precision": 84,
      "power": 78
    }
  },
  // ... 4 more sessions
]
```

### Example 3: ACL Risk Agent

```
Agent: "What's the ACL risk trend for this athlete?"

MCP Tool Call:
{
  "tool": "get_acl_risk_trend",
  "arguments": {
    "user_id": "user_123",
    "period_days": 30
  }
}

Response:
{
  "user_id": "user_123",
  "period_days": 30,
  "data_points": [
    { "date": "2025-09-16", "acl_risk": 48 },
    { "date": "2025-09-23", "acl_risk": 45 },
    { "date": "2025-09-30", "acl_risk": 42 },
    { "date": "2025-10-07", "acl_risk": 38 },
    { "date": "2025-10-16", "acl_risk": 35 }
  ],
  "trend_direction": "improving",
  "average_change": -3.25
}
```

### Example 4: Multi-Agent Query

```
Agent: "Analyze this session and compare to last session"

Step 1: Classification Agent
  Tool: classify_video → Get skills detected

Step 2: Past Sessions Agent  
  Tool: get_session_history → Get previous session
  
Step 3: Past Sessions Agent
  Tool: compare_sessions → Compare current vs previous

Step 4: ACL Risk Agent
  Tool: get_acl_risk_analysis → Get current risk
  Tool: get_acl_risk_trend → Get risk trend

Step 5: Synthesize all responses

Final Response:
"Your current session shows 3 skills: split leap, front aerial, and flicflac.
Compared to your last session (Oct 10):
- Motion IQ improved from 82 to 87 (+5)
- ACL Risk decreased from 42 to 35 (-7) ✓
- You added a new skill: front aerial!

Your ACL risk has been steadily improving over the past month.
Focus area: Knee alignment during flicflac landings."
```

---

## Running the Servers

### Terminal 1: MongoDB MCP Server
```bash
cd /Users/eishahemchand/meshTest/gymnastics-go-server/mcp-servers
export MONGODB_URI="your-mongodb-uri"
export MONGODB_DATABASE="gymnastics_analytics"
npm run start:mongodb
```

### Terminal 2: API MCP Server
```bash
cd /Users/eishahemchand/meshTest/gymnastics-go-server/mcp-servers
export API_BASE_URL="http://localhost:5004/api/v1"
npm run start:api
```

### Terminal 3: Go Server
```bash
cd /Users/eishahemchand/meshTest/gymnastics-go-server
export OPENAI_API_KEY="your-key"
go run cmd/server/main.go
```

---

## Testing MCP Tools

```bash
# Test with MCP inspector
npx @modelcontextprotocol/inspector node mongodb-server.js

# Or use Claude Desktop with the configuration above
```

---

## Architecture Benefits

✅ **Separation of Concerns**: Each agent has specific domain expertise  
✅ **Scalability**: Add new agents without affecting existing ones  
✅ **Reusability**: Tools can be shared across multiple agents  
✅ **Testability**: Each agent can be tested independently  
✅ **Maintainability**: Clear boundaries make updates easier  

---

**Next Steps**:
1. Install MCP SDK: `npm install @modelcontextprotocol/sdk`
2. Configure MongoDB connection
3. Test MCP servers individually
4. Integrate with Claude Desktop or custom AI interface
5. Build Master Orchestrator logic
























