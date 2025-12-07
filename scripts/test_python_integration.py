#!/usr/bin/env python3
"""
Test Python Integration Script
This script demonstrates how Go can call Python scripts
"""

import sys
import json
import argparse
import time

def test_python_integration():
    """Test function to demonstrate Python integration"""
    # Check if we're being called from Go (no TTY)
    is_from_go = not sys.stdout.isatty()
    
    if not is_from_go:
        print("🐍 Python script called from Go!")
        print(f"📊 Python version: {sys.version}")
        print(f"📁 Script arguments: {sys.argv}")
    
    # Simulate some processing
    time.sleep(0.1)  # Reduced sleep time
    
    # Return structured data
    result = {
        "success": True,
        "message": "Python integration working!",
        "python_version": sys.version.split('\n')[0],  # Just the version line
        "timestamp": time.time(),
        "processed_items": 42,
        "status": "completed"
    }
    
    # Only output JSON when called from Go
    if is_from_go:
        print(json.dumps(result))
    else:
        print(json.dumps(result, indent=2))
    
    return result

def main():
    parser = argparse.ArgumentParser(description='Test Python integration with Go')
    parser.add_argument('--test', action='store_true', help='Run test')
    parser.add_argument('--input', help='Input data')
    parser.add_argument('--output', help='Output file')
    
    args = parser.parse_args()
    
    if args.test:
        test_python_integration()
    else:
        print("🐍 Python script ready for Go integration")
        print("Usage: python3 test_python_integration.py --test")

if __name__ == "__main__":
    main()
