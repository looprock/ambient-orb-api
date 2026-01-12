#!/usr/bin/env python3
"""
Generate LSL scripts for each keyword with appropriate color configurations
"""

KEYWORDS = {
    # Positive sentiments
    "kindness": {
        "color": "Hot Pink",
        "hex": "#FF69B4",
        "avg": 64,
        "low": 32,
        "high": 96,
        "colors": {
            "low": "<1.000, 0.971, 0.988>",
            "mid": "<1.000, 0.706, 0.853>",
            "high": "<1.000, 0.412, 0.706>"
        }
    },
    "happiness": {
        "color": "Gold",
        "hex": "#FFD700",
        "avg": 80,
        "low": 40,
        "high": 120,
        "colors": {
            "low": "<1.000, 0.989, 0.900>",
            "mid": "<1.000, 0.922, 0.500>",
            "high": "<1.000, 0.843, 0.000>"
        }
    },
    "love": {
        "color": "Crimson Red",
        "hex": "#DC143C",
        "avg": 1494,
        "low": 747,
        "high": 2241,
        "colors": {
            "low": "<0.986, 0.939, 0.947>",
            "mid": "<0.931, 0.539, 0.618>",
            "high": "<0.863, 0.078, 0.235>"
        }
    },
    "peace": {
        "color": "Sky Blue",
        "hex": "#87CEEB",
        "avg": 571,
        "low": 285,
        "high": 856,
        "colors": {
            "low": "<0.947, 0.980, 0.992>",
            "mid": "<0.765, 0.904, 0.961>",
            "high": "<0.529, 0.808, 0.922>"
        }
    },
    "breakthrough": {
        "color": "Cyan",
        "hex": "#00CED1",
        "avg": 142,
        "low": 71,
        "high": 213,
        "colors": {
            "low": "<0.900, 0.980, 0.982>",
            "mid": "<0.500, 0.904, 0.910>",
            "high": "<0.000, 0.808, 0.820>"
        }
    },
    "recovery": {
        "color": "Lime Green",
        "hex": "#32CD32",
        "avg": 451,
        "low": 225,
        "high": 676,
        "colors": {
            "low": "<0.959, 0.980, 0.959>",
            "mid": "<0.598, 0.902, 0.598>",
            "high": "<0.196, 0.804, 0.196>"
        }
    },
    "victory": {
        "color": "Purple",
        "hex": "#9370DB",
        "avg": 711,
        "low": 355,
        "high": 1066,
        "colors": {
            "low": "<0.947, 0.943, 0.986>",
            "mid": "<0.788, 0.720, 0.929>",
            "high": "<0.576, 0.439, 0.859>"
        }
    },
    "growth": {
        "color": "Dark Green",
        "hex": "#006400",
        "avg": 1219,
        "low": 609,
        "high": 1828,
        "colors": {
            "low": "<0.900, 0.969, 0.900>",
            "mid": "<0.500, 0.696, 0.500>",
            "high": "<0.000, 0.392, 0.000>"
        }
    },
    "innovation": {
        "color": "Magenta",
        "hex": "#FF00FF",
        "avg": 484,
        "low": 242,
        "high": 726,
        "colors": {
            "low": "<1.000, 0.900, 1.000>",
            "mid": "<1.000, 0.500, 1.000>",
            "high": "<1.000, 0.000, 1.000>"
        }
    },
    "agreement": {
        "color": "Teal",
        "hex": "#008B8B",
        "avg": 522,
        "low": 261,
        "high": 783,
        "colors": {
            "low": "<0.900, 0.947, 0.947>",
            "mid": "<0.500, 0.773, 0.773>",
            "high": "<0.000, 0.545, 0.545>"
        }
    },
    # Negative sentiments
    "war": {
        "color": "Black",
        "hex": "#000000",
        "avg": 2159,
        "low": 1079,
        "high": 3238,
        "colors": {
            "low": "<0.900, 0.900, 0.900>",
            "mid": "<0.500, 0.500, 0.500>",
            "high": "<0.000, 0.000, 0.000>"
        }
    },
    "violence": {
        "color": "Dark Red",
        "hex": "#8B0000",
        "avg": 391,
        "low": 195,
        "high": 586,
        "colors": {
            "low": "<0.947, 0.900, 0.900>",
            "mid": "<0.773, 0.500, 0.500>",
            "high": "<0.545, 0.000, 0.000>"
        }
    },
    "sadness": {
        "color": "Blue",
        "hex": "#0000FF",
        "avg": 52,
        "low": 26,
        "high": 78,
        "colors": {
            "low": "<0.900, 0.900, 1.000>",
            "mid": "<0.500, 0.500, 1.000>",
            "high": "<0.000, 0.000, 1.000>"
        }
    },
    "anger": {
        "color": "Orange Red",
        "hex": "#FF4500",
        "avg": 139,
        "low": 64,
        "high": 208,
        "colors": {
            "low": "<1.000, 0.963, 0.900>",
            "mid": "<1.000, 0.635, 0.500>",
            "high": "<1.000, 0.271, 0.000>"
        }
    },
    "crisis": {
        "color": "Orange",
        "hex": "#FFA500",
        "avg": 715,
        "low": 357,
        "high": 1072,
        "colors": {
            "low": "<1.000, 0.982, 0.900>",
            "mid": "<1.000, 0.824, 0.500>",
            "high": "<1.000, 0.647, 0.000>"
        }
    },
    "collapse": {
        "color": "Saddle Brown",
        "hex": "#8B4513",
        "avg": 205,
        "low": 102,
        "high": 307,
        "colors": {
            "low": "<0.947, 0.963, 0.937>",
            "mid": "<0.773, 0.635, 0.537>",
            "high": "<0.545, 0.271, 0.075>"
        }
    },
    "conflict": {
        "color": "Yellow",
        "hex": "#FFFF00",
        "avg": 374,
        "low": 187,
        "high": 561,
        "colors": {
            "low": "<1.000, 1.000, 0.900>",
            "mid": "<1.000, 1.000, 0.500>",
            "high": "<1.000, 1.000, 0.000>"
        }
    },
    "scandal": {
        "color": "Indigo",
        "hex": "#4B0082",
        "avg": 122,
        "low": 61,
        "high": 183,
        "colors": {
            "low": "<0.929, 0.900, 0.951>",
            "mid": "<0.647, 0.500, 0.755>",
            "high": "<0.294, 0.000, 0.510>"
        }
    },
    "decline": {
        "color": "Gray",
        "hex": "#808080",
        "avg": 358,
        "low": 179,
        "high": 537,
        "colors": {
            "low": "<0.951, 0.951, 0.951>",
            "mid": "<0.751, 0.751, 0.751>",
            "high": "<0.502, 0.502, 0.502>"
        }
    },
    "threat": {
        "color": "Maroon",
        "hex": "#800000",
        "avg": 582,
        "low": 291,
        "high": 873,
        "colors": {
            "low": "<0.951, 0.900, 0.900>",
            "mid": "<0.751, 0.500, 0.500>",
            "high": "<0.502, 0.000, 0.000>"
        }
    }
}

LSL_TEMPLATE = """// Ambient Orb - {keyword_title}
// Queries sentiment API and sets color based on news article frequency
// {color} theme: Low activity = barely visible, High activity = full color

string API_URL = "https://your-api-domain.com/api/sentiment/{keyword}";
string API_KEY = "your-api-key-here"; // Set this to your API_KEY environment variable value

// Color definitions for {keyword} ({color} {hex})
// Monthly average: {avg}, Low < {low}, Mid: {low}-{high}, High > {high}
vector COLOR_LOW = {color_low};     // barely visible
vector COLOR_MID = {color_mid};     // midway
vector COLOR_HIGH = {color_high};    // full color

// Polling interval (12 hours = 43200 seconds)
float POLL_INTERVAL = 43200.0;

// HTTP request tracking
key http_request_id;

// Set the object's color and glow
setColor(vector color) {{
    llSetColor(color, ALL_SIDES);
    llSetLinkPrimitiveParamsFast(LINK_THIS, [
        PRIM_GLOW, ALL_SIDES, 0.2,
        PRIM_FULLBRIGHT, ALL_SIDES, TRUE
    ]);
}}

// Make HTTP request to sentiment API
querySentiment() {{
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
}}

default {{
    state_entry() {{
        llOwnerSay("{keyword_title} Orb initialized. Querying sentiment...");
        querySentiment();
        llSetTimerEvent(POLL_INTERVAL);
    }}

    timer() {{
        querySentiment();
    }}

    http_response(key request_id, integer status, list metadata, string body) {{
        if (request_id != http_request_id) return;

        if (status == 200) {{
            // Parse JSON response
            // Expected format: {{"level":"low|mid|high","count":123,"cached":true}}
            integer level_start = llSubStringIndex(body, "\\"level\\":\\"") + 9;
            integer level_end = llSubStringIndex(llGetSubString(body, level_start, -1), "\\"") + level_start;
            string level = llGetSubString(body, level_start, level_end - 1);

            // Set color based on level
            if (level == "low") {{
                setColor(COLOR_LOW);
                llOwnerSay("{keyword_title} sentiment: LOW");
            }}
            else if (level == "mid") {{
                setColor(COLOR_MID);
                llOwnerSay("{keyword_title} sentiment: MID");
            }}
            else if (level == "high") {{
                setColor(COLOR_HIGH);
                llOwnerSay("{keyword_title} sentiment: HIGH");
            }}
            else {{
                llOwnerSay("Unknown level: " + level);
            }}
        }}
        else if (status == 401) {{
            llOwnerSay("Error: Invalid API key");
        }}
        else {{
            llOwnerSay("Error: HTTP " + (string)status + " - " + body);
        }}
    }}

    touch_start(integer num_detected) {{
        llOwnerSay("Manually refreshing sentiment data...");
        querySentiment();
    }}
}}
"""

def generate_lsl_scripts():
    """Generate LSL script for each keyword"""
    import os

    output_dir = "../lsl/ambient-orb"
    os.makedirs(output_dir, exist_ok=True)

    for keyword, config in KEYWORDS.items():
        script_content = LSL_TEMPLATE.format(
            keyword=keyword,
            keyword_title=keyword.capitalize(),
            color=config["color"],
            hex=config["hex"],
            avg=config["avg"],
            low=config["low"],
            high=config["high"],
            color_low=config["colors"]["low"],
            color_mid=config["colors"]["mid"],
            color_high=config["colors"]["high"]
        )

        output_file = os.path.join(output_dir, f"{keyword}.lsl")
        with open(output_file, "w") as f:
            f.write(script_content)

        print(f"Generated: {output_file}")

if __name__ == "__main__":
    generate_lsl_scripts()
    print("\nAll LSL scripts generated successfully!")
