#!/usr/bin/env node
/**
 * MCP Server for Gymnastics Go API
 * Provides tools to query the Go server endpoints
 */

import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import {
  CallToolRequestSchema,
  ListToolsRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';
import fetch from 'node-fetch';

const API_BASE_URL = process.env.API_BASE_URL || 'http://localhost:5004/api/v1';

const server = new Server(
  {
    name: 'gymnastics-api-server',
    version: '1.0.0',
  },
  {
    capabilities: {
      tools: {},
    },
  }
);

// ============================================================================
// CLASSIFICATION AGENT TOOLS
// ============================================================================

const classificationTools = [
  {
    name: 'classify_video',
    description: 'Classify gymnastics actions in a video using Tree of Thought',
    inputSchema: {
      type: 'object',
      properties: {
        video_path: {
          type: 'string',
          description: 'Path to video file',
        },
        fps: {
          type: 'number',
          description: 'Frames per second to extract',
          default: 10,
        },
        start_time: {
          type: 'number',
          description: 'Start time in seconds',
        },
        end_time: {
          type: 'number',
          description: 'End time in seconds',
        },
      },
      required: ['video_path'],
    },
  },
  {
    name: 'get_classification_results',
    description: 'Retrieve classification results for a job',
    inputSchema: {
      type: 'object',
      properties: {
        job_id: {
          type: 'string',
          description: 'Classification job ID',
        },
      },
      required: ['job_id'],
    },
  },
  {
    name: 'get_skill_timeline',
    description: 'Get temporal timeline of skills detected in a session',
    inputSchema: {
      type: 'object',
      properties: {
        job_id: {
          type: 'string',
          description: 'Classification job ID',
        },
      },
      required: ['job_id'],
    },
  },
];

// ============================================================================
// ANALYTICS AGENT TOOLS
// ============================================================================

const analyticsTools = [
  {
    name: 'get_comprehensive_analytics',
    description: 'Get all analytics for a session (Motion IQ, ACL, Precision, Power)',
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
    name: 'get_per_frame_statistics',
    description: 'Get detailed frame-by-frame statistics',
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
];

// ============================================================================
// VIDEO LIBRARY AGENT TOOLS
// ============================================================================

const videoLibraryTools = [
  {
    name: 'get_video_url',
    description: 'Get streaming URL for a video',
    inputSchema: {
      type: 'object',
      properties: {
        video_id: {
          type: 'string',
          description: 'Video ID',
        },
      },
      required: ['video_id'],
    },
  },
  {
    name: 'search_videos',
    description: 'Search for videos by criteria',
    inputSchema: {
      type: 'object',
      properties: {
        user_id: {
          type: 'string',
          description: 'Filter by user',
        },
        event: {
          type: 'string',
          description: 'Filter by event',
        },
        limit: {
          type: 'number',
          default: 10,
        },
      },
    },
  },
];

// ============================================================================
// TOOL HANDLERS
// ============================================================================

async function handleClassifyVideo({ video_path, fps = 10, start_time, end_time }) {
  // This would upload video to the server
  // For now, return mock structure
  const response = await fetch(`${API_BASE_URL}/classify/video`, {
    method: 'POST',
    // FormData with video file would go here
  });
  return await response.json();
}

async function handleGetClassificationResults({ job_id }) {
  const response = await fetch(`${API_BASE_URL}/classify/job/${job_id}`);
  return await response.json();
}

async function handleGetSkillTimeline({ job_id }) {
  const results = await handleGetClassificationResults({ job_id });
  
  if (!results.result || !results.result.frame_mappings) {
    return { error: 'No classification results found' };
  }
  
  // Build skill timeline
  const timeline = [];
  let currentSkill = null;
  let startFrame = null;
  
  const frames = Object.keys(results.result.frame_mappings).sort();
  
  frames.forEach((frameName, idx) => {
    const classification = results.result.frame_mappings[frameName];
    
    if (classification.action !== currentSkill) {
      if (currentSkill !== null) {
        timeline.push({
          skill: currentSkill,
          start_frame: startFrame,
          end_frame: idx,
          duration_frames: idx - startFrame + 1
        });
      }
      currentSkill = classification.action;
      startFrame = idx + 1;
    }
  });
  
  // Add last skill
  if (currentSkill !== null) {
    timeline.push({
      skill: currentSkill,
      start_frame: startFrame,
      end_frame: frames.length,
      duration_frames: frames.length - startFrame + 1
    });
  }
  
  return { job_id, timeline };
}

async function handleGetComprehensiveAnalytics({ session_id }) {
  const response = await fetch(`${API_BASE_URL}/getSession/${session_id}`);
  const session = await response.json();
  return session.analytics || {};
}

async function handleGetPerFrameStatistics({ session_id }) {
  const response = await fetch(`${API_BASE_URL}/getPerFrameStatistics?session_id=${session_id}`);
  return await response.json();
}

// ============================================================================
// MCP SERVER SETUP
// ============================================================================

server.setRequestHandler(ListToolsRequestSchema, async () => {
  return {
    tools: [
      ...classificationTools,
      ...analyticsTools,
      ...videoLibraryTools,
    ],
  };
});

server.setRequestHandler(CallToolRequestSchema, async (request) => {
  const { name, arguments: args } = request.params;
  
  try {
    let result;
    
    switch (name) {
      // Classification Agent
      case 'classify_video':
        result = await handleClassifyVideo(args);
        break;
      case 'get_classification_results':
        result = await handleGetClassificationResults(args);
        break;
      case 'get_skill_timeline':
        result = await handleGetSkillTimeline(args);
        break;
      
      // Analytics Agent
      case 'get_comprehensive_analytics':
        result = await handleGetComprehensiveAnalytics(args);
        break;
      case 'get_per_frame_statistics':
        result = await handleGetPerFrameStatistics(args);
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

// Start server
async function main() {
  const transport = new StdioServerTransport();
  await server.connect(transport);
  
  console.error('🤖 Gymnastics API MCP Server running');
  console.error('📊 Available Tools:');
  console.error('   Classification Agent: 3 tools');
  console.error('   Analytics Agent: 2 tools');
  console.error('   Video Library Agent: 2 tools');
  console.error('   Total: 7 tools');
}

main().catch((error) => {
  console.error('Fatal error:', error);
  process.exit(1);
});
























