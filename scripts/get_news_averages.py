import requests
import os

# Positive keywords:

# breakthrough - scientific/technological advances, major achievements
# recovery - economic improvements, health recoveries, rebounds
# victory - wins, successes, triumphs
# growth - economic expansion, development, progress
# innovation - new technologies, creative solutions
# agreement - diplomatic successes, deals, resolutions

# Negative keywords:

# crisis - emergencies, urgent problems, disasters
# collapse - failures, breakdowns, crashes
# conflict - wars, disputes, tensions
# scandal - corruption, wrongdoing, controversies
# decline - economic downturns, deterioration, drops
# threat - dangers, risks, warnings

keywords = [
    "kindness",
    "happiness",
    "love",
    "peace",
    "breakthrough",
    "recovery",
    "victory",
    "growth",
    "innovation",
    "agreement",
    "war",
    "violence",
    "sadness",
    "anger",
    "crisis",
    "collapse",
    "conflict",
    "scandal",
    "decline",
    "threat",
]

# keywords = ["kindness"]

api_key = os.getenv("NEWS_API_KEY")
results = {}

def get_news_averages(keyword):
    url = f"https://newsapi.org/v2/everything?apiKey={api_key}&q={keyword}&from=2025-12-12&to=2026-01-10"
    response = requests.get(url)
    data = response.json()
    # print(data)
    total = data["totalResults"]
    avg = int(total) / 29
    return int(avg)

def main():
    for keyword in keywords:
        avg = get_news_averages(keyword)
        results[keyword] = avg
    print(results)

if __name__ == "__main__":
    main()
