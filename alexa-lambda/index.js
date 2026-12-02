const CHOREQUEST_URL = (process.env.CHOREQUEST_URL || "").replace(/\/$/, "");
const CHOREQUEST_PIN = process.env.CHOREQUEST_PIN;
const DEFAULT_LIST_ID = process.env.DEFAULT_LIST_ID;

function getSessionCookies(response) {
  const setCookie = response.headers.get("set-cookie");
  const cookies = (setCookie || "")
    .split(/,(?=\s*[^;,]+=)/)
    .map((cookie) => cookie.trim().split(";")[0]);
  const site = cookies.find((cookie) => /^site_token=.+/.test(cookie));
  const user = cookies.find((cookie) => /^user_token=.+/.test(cookie));
  if (!site || !user) {
    throw new Error("ChoreQuest did not return both Alexa session cookies");
  }
  return `${site}; ${user}`;
}

async function login() {
  if (!CHOREQUEST_URL || !CHOREQUEST_PIN || !DEFAULT_LIST_ID) {
    throw new Error(
      "CHOREQUEST_URL, CHOREQUEST_PIN, and DEFAULT_LIST_ID must be configured"
    );
  }

  const response = await fetch(`${CHOREQUEST_URL}/api/site/login`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({
      pin: CHOREQUEST_PIN
    })
  });

  if (!response.ok) {
    throw new Error(`ChoreQuest login failed with HTTP ${response.status}`);
  }

  const session = await response.json();
  if (session.type !== "user" || session.user?.name !== "Alexa") {
    throw new Error('CHOREQUEST_PIN must be the PIN for the ChoreQuest user named "Alexa"');
  }

  return getSessionCookies(response);
}

async function addItem(name, quantity) {
  const cookie = await login();

  const response = await fetch(
    `${CHOREQUEST_URL}/api/shopping/lists/${DEFAULT_LIST_ID}/items`,
    {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "Cookie": cookie
      },
      body: JSON.stringify({
        name,
        category: "",
        quantity
      })
    }
  );

  if (!response.ok) {
    const body = await response.text();
    throw new Error(
      `ChoreQuest item request failed with HTTP ${response.status}: ${body}`
    );
  }

  return response.json();
}

function parseRequest(text) {
  const value = (text || "").trim();
  const match = value.match(/^(\d+)\s+(.+)$/);

  if (match) {
    return {
      quantity: match[1],
      name: match[2]
    };
  }

  return {
    quantity: "1",
    name: value
  };
}

function alexaResponse(speech, shouldEndSession = true, reprompt = null) {
  const response = {
    outputSpeech: {
      type: "PlainText",
      text: speech
    },
    shouldEndSession
  };

  if (reprompt) {
    response.reprompt = {
      outputSpeech: {
        type: "PlainText",
        text: reprompt
      }
    };
  }

  return {
    version: "1.0",
    response
  };
}

exports.handler = async (event) => {
  console.log("Alexa request type:", event?.request?.type);

  try {
    if (event?.request?.type === "LaunchRequest") {
      return alexaResponse(
        "ChoreQuest Shopping is ready.",
        false,
        "What item should I add?"
      );
    }

    if (event?.request?.type === "SessionEndedRequest") {
      return alexaResponse("Goodbye.");
    }

    if (event?.request?.type === "IntentRequest") {
      const intentName = event.request.intent?.name;

      if (intentName === "AMAZON.HelpIntent") {
        return alexaResponse(
          "Say add milk to the shopping list.",
          false,
          "What item should I add?"
        );
      }

      if (
        intentName === "AMAZON.CancelIntent" ||
        intentName === "AMAZON.StopIntent"
      ) {
        return alexaResponse("Goodbye.");
      }

      if (intentName === "AddShoppingItemIntent") {
        const spokenText = event.request.intent?.slots?.item?.value;

        if (!spokenText) {
          return alexaResponse(
            "What item should I add?",
            false,
            "Tell me the item name."
          );
        }

        const parsed = parseRequest(spokenText);
        await addItem(parsed.name, parsed.quantity);

        return alexaResponse(`Added ${spokenText} to the shopping list.`);
      }
    }

    return alexaResponse("Sorry, I did not understand that.");
  } catch (error) {
    console.error("ChoreQuest Alexa error:", error);
    return alexaResponse("I could not add that item to ChoreQuest.");
  }
};

