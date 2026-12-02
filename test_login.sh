#!/bin/bash

# Test unified login flow
BASE_URL="http://localhost:8080"

echo "Testing login endpoint..."

# Test 1: Guest access with PIN 0000
echo -e "\n--- Test 1: Guest access with PIN 0000 ---"
curl -X POST "$BASE_URL/api/site/login" \
  -H "Content-Type: application/json" \
  -d '{"pin":"0000"}' \
  -v 2>&1 | grep -E "(< HTTP|site_token|type|unauthorized)"

# Test 2: Admin access with PIN 1234
echo -e "\n--- Test 2: Admin access with PIN 1234 ---"
curl -X POST "$BASE_URL/api/site/login" \
  -H "Content-Type: application/json" \
  -d '{"pin":"1234"}' \
  -v 2>&1 | grep -E "(< HTTP|site_token|admin_token|type)"

# Test 3: Invalid PIN (should still grant site access)
echo -e "\n--- Test 3: Invalid PIN (should grant guest access) ---"
curl -X POST "$BASE_URL/api/site/login" \
  -H "Content-Type: application/json" \
  -d '{"pin":"9999"}' \
  -v 2>&1 | grep -E "(< HTTP|site_token|type)"

echo -e "\nAll tests completed!"
