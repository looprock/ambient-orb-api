// Ambient Orb - Agreement
// Queries sentiment API and sets color based on news article frequency
// Teal theme: Low activity = barely visible, High activity = full color

string API_URL = "https://your-api-domain.com/api/sentiment/agreement";
string API_KEY = "your-api-key-here"; // Set this to your API_KEY environment variable value

// Color definitions for agreement (Teal #008B8B)
// Monthly average: 522, Low < 261, Mid: 261-783, High > 783
vector COLOR_LOW = <0.900, 0.947, 0.947>;     // barely visible
vector COLOR_MID = <0.500, 0.773, 0.773>;     // midway
vector COLOR_HIGH = <0.000, 0.545, 0.545>;    // full color

// Polling interval (12 hours = 43200 seconds)
float POLL_INTERVAL = 43200.0;

// HTTP request tracking
key http_request_id;

// Set the object's color and glow
setColor(vector color) {
    llSetColor(color, ALL_SIDES);
    llSetLinkPrimitiveParamsFast(LINK_THIS, [
        PRIM_GLOW, ALL_SIDES, 0.2,
        PRIM_FULLBRIGHT, ALL_SIDES, TRUE
    ]);
}

// Make HTTP request to sentiment API
querySentiment() {
    list headers = [
        "Authorization", "Bearer " + API_KEY,
        "Content-Type", "application/json"
    ];

    http_request_id = llHTTPRequest(
        API_URL,
        [
            HTTP_METHOD, "GET",
            HTTP_CUSTOM_HEADER, "Authorization", "Bearer " + API_KEY
        ],
        ""
    );
}

default {
    state_entry() {
        llOwnerSay("Agreement Orb initialized. Querying sentiment...");
        querySentiment();
        llSetTimerEvent(POLL_INTERVAL);
    }

    timer() {
        querySentiment();
    }

    http_response(key request_id, integer status, list metadata, string body) {
        if (request_id != http_request_id) return;

        if (status == 200) {
            // Parse JSON response
            // Expected format: {"level":"low|mid|high","count":123,"cached":true}
            integer level_start = llSubStringIndex(body, "\"level\":\"") + 9;
            integer level_end = llSubStringIndex(llGetSubString(body, level_start, -1), "\"") + level_start;
            string level = llGetSubString(body, level_start, level_end - 1);

            // Set color based on level
            if (level == "low") {
                setColor(COLOR_LOW);
                llOwnerSay("Agreement sentiment: LOW");
            }
            else if (level == "mid") {
                setColor(COLOR_MID);
                llOwnerSay("Agreement sentiment: MID");
            }
            else if (level == "high") {
                setColor(COLOR_HIGH);
                llOwnerSay("Agreement sentiment: HIGH");
            }
            else {
                llOwnerSay("Unknown level: " + level);
            }
        }
        else if (status == 401) {
            llOwnerSay("Error: Invalid API key");
        }
        else {
            llOwnerSay("Error: HTTP " + (string)status + " - " + body);
        }
    }

    touch_start(integer num_detected) {
        llOwnerSay("Manually refreshing sentiment data...");
        querySentiment();
    }
}
