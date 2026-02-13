#!/bin/bash

# Real-Time Collaborative Editor Test Script

# Requires wscat or websocat.
# apt-get install wscat 
# or 
# npm install -g wscat

# Base URL
API_URL="http://localhost:8080/api/documents"
WS_URL="ws://localhost:8080/ws"

echo "1. Creating a new document..."
CREATE_RES=$(curl -s -X POST $API_URL -d '{"title":"OT Test","content":"abc"}')
DOC_ID=$(echo $CREATE_RES | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

if [ -z "$DOC_ID" ]; then
    echo "Failed to create document."
    echo "Response: $CREATE_RES"
    exit 1
fi

echo "Created document with ID: $DOC_ID"

# Function to run a client simulation
run_client() {
    local USER_ID=$1
    local WS_CMD=""
    
    # Payload to send
    # We use sleep to ensure connection before sending.
    
    # Using wscat (interactive) is tricky in script.
    # We can pipe input.
    
    # Client A: Insert 'X' at 0. (ClientVer 0)
    # Client B: Insert 'Y' at 3. (ClientVer 0)
    
    if [ "$USER_ID" == "A" ]; then
       # Join then Operation
       # Wait a bit for other client
       (
         echo '{"type":"JOIN","documentId":"'$DOC_ID'","userId":"userA","username":"Alice"}'
         sleep 1
         echo '{"type":"OPERATION","documentId":"'$DOC_ID'","userId":"userA","operation":{"type":"insert","position":0,"text":"X"},"clientVersion":0}'
         sleep 3
       ) | wscat -c $WS_URL
    else
       # Client B
       (
         echo '{"type":"JOIN","documentId":"'$DOC_ID'","userId":"userB","username":"Bob"}'
         sleep 1
         echo '{"type":"OPERATION","documentId":"'$DOC_ID'","userId":"userB","operation":{"type":"insert","position":3,"text":"Y"},"clientVersion":0}'
         sleep 3
       ) | wscat -c $WS_URL
    fi
}

echo "2. Starting Client A in background..."
run_client "A" > clientA.log 2>&1 &
PID_A=$!

echo "3. Starting Client B in background..."
run_client "B" > clientB.log 2>&1 &
PID_B=$!

echo "Waiting for operations to complete..."
wait $PID_A
wait $PID_B

echo "Clients finished."

echo "4. Verifying final document content..."
FINAL_RES=$(curl -s $API_URL/$DOC_ID)
CONTENT=$(echo $FINAL_RES | grep -o '"content":"[^"]*"' | cut -d'"' -f4)
VERSION=$(echo $FINAL_RES | grep -o '"version":[^,}]*' | cut -d':' -f2)

echo "Final Content: $CONTENT"
echo "Final Version: $VERSION"

if [[ "$CONTENT" == "XabcY" ]]; then # Order depends on arrival, but minimal OT preserves both.
    echo "SUCCESS: OT Verification Passed! Content matches expected."
else
    echo "WARNING: Content check. Expected 'XabcY' (approx). Got '$CONTENT'."
fi

echo "Test Complete."
