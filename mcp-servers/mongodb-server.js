#!/usr/bin/env node
/**
 * MCP Server for MongoDB - Gymnastics Analytics
 * Provides tools for various agents to query the database
 */

import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import {
  CallToolRequestSchema,
  ListToolsRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';
import { MongoClient } from 'mongodb';

// MongoDB connection
const MONGODB_URI = process.env.MONGODB_URI || 'mongodb://localhost:27017';
const DB_NAME = process.env.MONGODB_DATABASE || 'gymnastics_analytics';

let mongoClient;
let db;

// Initialize MongoDB connection
async function initMongo() {
  mongoClient = new MongoClient(MONGODB_URI);
  await mongoClient.connect();
  db = mongoClient.db(DB_NAME);
  console.error('✅ Connected to MongoDB');
}

// Create MCP server
const server = new Server(
  {
    name: 'gymnastics-mongodb-server',
    version: '1.0.0',
  },
  {
    capabilities: {
      tools: {},
    },
  }
);

// ============================================================================
// USER PROFILE AGENT TOOLS
// ============================================================================

const userProfileTools = [
  {
    name: 'get_user_profile',
    description: 'Retrieve complete athlete or coach profile from MongoDB',
    inputSchema: {
      type: 'object',
      properties: {
        user_id: {
          type: 'string',
          description: 'Unique user identifier',
        },
      },
      required: ['user_id'],
    },
  },
  {
    name: 'get_user_events',
    description: 'Get events that athlete competes in (BB, FX, VT, UB)',
    inputSchema: {
      type: 'object',
      properties: {
        user_id: {
          type: 'string',
          description: 'User ID',
        },
      },
      required: ['user_id'],
    },
  },
  {
    name: 'get_injury_history',
    description: 'Retrieve athlete injury history for ACL risk assessment',
    inputSchema: {
      type: 'object',
      properties: {
        user_id: {
          type: 'string',
          description: 'User ID',
        },
      },
      required: ['user_id'],
    },
  },
];

// ============================================================================
// PAST SESSIONS AGENT TOOLS
// ============================================================================

const pastSessionsTools = [
  {
    name: 'get_session_history',
    description: 'Retrieve past training sessions for an athlete',
    inputSchema: {
      type: 'object',
      properties: {
        user_id: {
          type: 'string',
          description: 'User ID',
        },
        limit: {
          type: 'number',
          description: 'Max number of sessions to retrieve',
          default: 10,
        },
        event: {
          type: 'string',
          description: 'Filter by event (BB, FX, VT, UB)',
        },
      },
      required: ['user_id'],
    },
  },
  {
    name: 'get_session_details',
    description: 'Get complete details for a specific session',
    inputSchema: {
      type: 'object',
      properties: {
        session_id: {
          type: 'string',
          description: 'Session ID',
        },
      },
      required: ['session_id'],
    },
  },
  {
    name: 'compare_sessions',
    description: 'Compare metrics between two sessions',
    inputSchema: {
      type: 'object',
      properties: {
        session_id_1: {
          type: 'string',
          description: 'First session ID',
        },
        session_id_2: {
          type: 'string',
          description: 'Second session ID',
        },
      },
      required: ['session_id_1', 'session_id_2'],
    },
  },
  {
    name: 'get_recent_analytics',
    description: 'Get analytics for recent sessions (trend analysis)',
    inputSchema: {
      type: 'object',
      properties: {
        user_id: {
          type: 'string',
          description: 'User ID',
        },
        days: {
          type: 'number',
          description: 'Number of days to look back',
          default: 30,
        },
      },
      required: ['user_id'],
    },
  },
];

// ============================================================================
// ACL RISK AGENT TOOLS
// ============================================================================

const aclRiskTools = [
  {
    name: 'get_acl_risk_analysis',
    description: 'Get ACL risk analysis for a session',
    inputSchema: {
      type: 'object',
      properties: {
        session_id: {
          type: 'string',
          description: 'Session ID',
        },
      },
      required: ['session_id'],
    },
  },
  {
    name: 'get_high_risk_frames',
    description: 'Retrieve frames with ACL risk above threshold',
    inputSchema: {
      type: 'object',
      properties: {
        session_id: {
          type: 'string',
          description: 'Session ID',
        },
        risk_threshold: {
          type: 'number',
          description: 'Risk threshold (0-100)',
          default: 60,
        },
      },
      required: ['session_id'],
    },
  },
  {
    name: 'get_acl_risk_trend',
    description: 'Analyze ACL risk trend over multiple sessions',
    inputSchema: {
      type: 'object',
      properties: {
        user_id: {
          type: 'string',
          description: 'User ID',
        },
        period_days: {
          type: 'number',
          description: 'Period in days',
          default: 30,
        },
      },
      required: ['user_id'],
    },
  },
];

// ============================================================================
// TOOL HANDLERS
// ============================================================================

async function handleGetUserProfile({ user_id }) {
  const user = await db.collection('users').findOne({ user_id });
  if (!user) {
    return { error: 'User not found', user_id };
  }
  return user;
}

async function handleGetUserEvents({ user_id }) {
  const user = await db.collection('users').findOne({ user_id }, { projection: { events: 1 } });
  return user?.events || [];
}

async function handleGetInjuryHistory({ user_id }) {
  const user = await db.collection('users').findOne({ user_id }, { projection: { injury_history: 1 } });
  return user?.injury_history || [];
}

async function handleGetSessionHistory({ user_id, limit = 10, event }) {
  const query = { user_id };
  if (event) query.event = event;
  
  const sessions = await db.collection('sessions')
    .find(query)
    .sort({ date: -1 })
    .limit(limit)
    .toArray();
  
  return sessions;
}

async function handleGetSessionDetails({ session_id }) {
  const session = await db.collection('sessions').findOne({ session_id });
  if (!session) {
    return { error: 'Session not found', session_id };
  }
  return session;
}

async function handleCompareSessions({ session_id_1, session_id_2 }) {
  const [s1, s2] = await Promise.all([
    db.collection('sessions').findOne({ session_id: session_id_1 }),
    db.collection('sessions').findOne({ session_id: session_id_2 })
  ]);
  
  if (!s1 || !s2) {
    return { error: 'One or both sessions not found' };
  }
  
  const improvements = {};
  if (s1.analytics && s2.analytics) {
    for (const metric in s1.analytics) {
      if (typeof s1.analytics[metric] === 'number' && typeof s2.analytics[metric] === 'number') {
        improvements[metric] = {
          session_1: s1.analytics[metric],
          session_2: s2.analytics[metric],
          change: s2.analytics[metric] - s1.analytics[metric],
          percent_change: ((s2.analytics[metric] - s1.analytics[metric]) / s1.analytics[metric] * 100).toFixed(1)
        };
      }
    }
  }
  
  return {
    session_1: { id: session_id_1, date: s1.date, analytics: s1.analytics },
    session_2: { id: session_id_2, date: s2.date, analytics: s2.analytics },
    improvements
  };
}

async function handleGetRecentAnalytics({ user_id, days = 30 }) {
  const cutoffDate = new Date();
  cutoffDate.setDate(cutoffDate.getDate() - days);
  
  const sessions = await db.collection('sessions')
    .find({
      user_id,
      date: { $gte: cutoffDate }
    })
    .sort({ date: 1 })
    .toArray();
  
  return sessions.map(s => ({
    session_id: s.session_id,
    date: s.date,
    event: s.event,
    analytics: s.analytics
  }));
}

async function handleGetAclRiskAnalysis({ session_id }) {
  const session = await db.collection('sessions').findOne({ session_id });
  if (!session) {
    return { error: 'Session not found' };
  }
  
  return {
    session_id,
    acl_risk_score: session.analytics?.acl_risk || 0,
    risk_level: categorizeRisk(session.analytics?.acl_risk),
    per_frame_risks: session.per_frame_stats?.map(f => ({
      frame_number: f.frame_number,
      acl_risk: f.acl_risk
    })) || []
  };
}

async function handleGetHighRiskFrames({ session_id, risk_threshold = 60 }) {
  const session = await db.collection('sessions').findOne({ session_id });
  if (!session || !session.per_frame_stats) {
    return { error: 'Session or frame stats not found' };
  }
  
  const highRiskFrames = session.per_frame_stats.filter(f => f.acl_risk > risk_threshold);
  
  return {
    session_id,
    risk_threshold,
    high_risk_frames: highRiskFrames,
    count: highRiskFrames.length,
    percentage: (highRiskFrames.length / session.per_frame_stats.length * 100).toFixed(1)
  };
}

async function handleGetAclRiskTrend({ user_id, period_days = 30 }) {
  const cutoffDate = new Date();
  cutoffDate.setDate(cutoffDate.getDate() - period_days);
  
  const sessions = await db.collection('sessions')
    .find({
      user_id,
      date: { $gte: cutoffDate },
      'analytics.acl_risk': { $exists: true }
    })
    .sort({ date: 1 })
    .toArray();
  
  const trend = sessions.map(s => ({
    date: s.date,
    session_id: s.session_id,
    acl_risk: s.analytics.acl_risk,
    event: s.event
  }));
  
  // Calculate trend direction
  const avgFirst = trend.slice(0, Math.floor(trend.length / 2))
    .reduce((sum, s) => sum + s.acl_risk, 0) / Math.floor(trend.length / 2);
  const avgLast = trend.slice(Math.floor(trend.length / 2))
    .reduce((sum, s) => sum + s.acl_risk, 0) / Math.ceil(trend.length / 2);
  
  return {
    user_id,
    period_days,
    data_points: trend,
    trend_direction: avgLast < avgFirst ? 'improving' : 'worsening',
    average_change: (avgLast - avgFirst).toFixed(2)
  };
}

// Helper function
function categorizeRisk(riskScore) {
  if (riskScore < 30) return 'low';
  if (riskScore < 50) return 'moderate';
  if (riskScore < 70) return 'high';
  return 'critical';
}

// ============================================================================
// MCP SERVER SETUP
// ============================================================================

// List all tools
server.setRequestHandler(ListToolsRequestSchema, async () => {
  return {
    tools: [
      ...userProfileTools,
      ...pastSessionsTools,
      ...aclRiskTools,
    ],
  };
});

// Handle tool calls
server.setRequestHandler(CallToolRequestSchema, async (request) => {
  const { name, arguments: args } = request.params;
  
  try {
    let result;
    
    // User Profile Agent Tools
    switch (name) {
      case 'get_user_profile':
        result = await handleGetUserProfile(args);
        break;
      case 'get_user_events':
        result = await handleGetUserEvents(args);
        break;
      case 'get_injury_history':
        result = await handleGetInjuryHistory(args);
        break;
      
      // Past Sessions Agent Tools
      case 'get_session_history':
        result = await handleGetSessionHistory(args);
        break;
      case 'get_session_details':
        result = await handleGetSessionDetails(args);
        break;
      case 'compare_sessions':
        result = await handleCompareSessions(args);
        break;
      case 'get_recent_analytics':
        result = await handleGetRecentAnalytics(args);
        break;
      
      // ACL Risk Agent Tools
      case 'get_acl_risk_analysis':
        result = await handleGetAclRiskAnalysis(args);
        break;
      case 'get_high_risk_frames':
        result = await handleGetHighRiskFrames(args);
        break;
      case 'get_acl_risk_trend':
        result = await handleGetAclRiskTrend(args);
        break;
      
      default:
        throw new Error(`Unknown tool: ${name}`);
    }
    
    return {
      content: [
        {
          type: 'text',
          text: JSON.stringify(result, null, 2),
        },
      ],
    };
  } catch (error) {
    return {
      content: [
        {
          type: 'text',
          text: JSON.stringify({ error: error.message }, null, 2),
        },
      ],
      isError: true,
    };
  }
});

// ============================================================================
// START SERVER
// ============================================================================

async function main() {
  await initMongo();
  
  const transport = new StdioServerTransport();
  await server.connect(transport);
  
  console.error('🤖 Gymnastics MongoDB MCP Server running');
  console.error('📊 Available Tools:');
  console.error('   User Profile Agent: 3 tools');
  console.error('   Past Sessions Agent: 4 tools');
  console.error('   ACL Risk Agent: 3 tools');
  console.error('   Total: 10 tools');
}

main().catch((error) => {
  console.error('Fatal error:', error);
  process.exit(1);
});
























