#!/bin/bash

# Configuration
API_URL="http://localhost:8080"
EMAIL="test_$(date +%s)@example.com" # Email unique à chaque run
PASSWORD="SecurePassword123!"

echo "--- 🧪 Test Manuel de l'API Auth ---"
echo "Cible : $API_URL"
echo "Email de test : $EMAIL"
echo ""

# 1. Test Inscription (Register)
echo "1️⃣  Tentative d'inscription..."
REGISTER_RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$API_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"$EMAIL\",
    \"username\": \"user_$(date +%s)\",
    \"password\": \"$PASSWORD\",
    \"first_name\": \"Jean\",
    \"last_name\": \"Testeur\"
  }")

HTTP_CODE=$(echo "$REGISTER_RESPONSE" | tail -n1)
BODY=$(echo "$REGISTER_RESPONSE" | head -n-1)

if [ "$HTTP_CODE" -eq 201 ]; then
    echo "Inscription réussie (HTTP 201)"
    echo "Réponse : $BODY"
else
    echo "Échec de l'inscription (HTTP $HTTP_CODE)"
    echo "Réponse : $BODY"
    exit 1
fi

echo ""

# 2. Test Connexion (Login)
echo "2️⃣  Tentative de connexion..."
LOGIN_RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$API_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"$EMAIL\",
    \"password\": \"$PASSWORD\"
  }")

HTTP_CODE=$(echo "$LOGIN_RESPONSE" | tail -n1)
BODY=$(echo "$LOGIN_RESPONSE" | head -n-1)

if [ "$HTTP_CODE" -eq 200 ]; then
    echo "✅ Connexion réussie (HTTP 200)"
    echo "Réponse : $BODY"
    
    # Extraction du token (très basique, juste pour l'affichage)
    TOKEN=$(echo "$BODY" | grep -o '"token":"[^"]*' | cut -d'"' -f4)
    echo "🔑 Token JWT reçu : ${TOKEN:0:20}..."
else
    echo "❌ Échec de la connexion (HTTP $HTTP_CODE)"
    echo "Réponse : $BODY"
    exit 1
fi

echo ""
echo "🎉 Tous les tests sont passés !"
