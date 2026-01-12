# Ambient Orb LSL Scripts

This directory contains 20 individual LSL scripts for Second Life/OpenSim ambient orb objects. Each script queries the Ambient Orb API for a specific sentiment keyword and sets the object's color based on news article frequency.

## Available Scripts

### Positive Sentiments
- `kindness.lsl` - Hot Pink (#FF69B4)
- `happiness.lsl` - Gold (#FFD700)
- `love.lsl` - Crimson Red (#DC143C)
- `peace.lsl` - Sky Blue (#87CEEB)
- `breakthrough.lsl` - Cyan (#00CED1)
- `recovery.lsl` - Lime Green (#32CD32)
- `victory.lsl` - Purple (#9370DB)
- `growth.lsl` - Dark Green (#006400)
- `innovation.lsl` - Magenta (#FF00FF)
- `agreement.lsl` - Teal (#008B8B)

### Negative Sentiments
- `war.lsl` - Black (#000000)
- `violence.lsl` - Dark Red (#8B0000)
- `sadness.lsl` - Blue (#0000FF)
- `anger.lsl` - Orange Red (#FF4500)
- `crisis.lsl` - Orange (#FFA500)
- `collapse.lsl` - Saddle Brown (#8B4513)
- `conflict.lsl` - Yellow (#FFFF00)
- `scandal.lsl` - Indigo (#4B0082)
- `decline.lsl` - Gray (#808080)
- `threat.lsl` - Maroon (#800000)

## Installation

### 1. Configure the Script

Before using, edit these two lines in each script:

```lsl
string API_URL = "https://your-api-domain.com/api/sentiment/kindness";
string API_KEY = "your-api-key-here";
```

Replace:
- `your-api-domain.com` with your API server domain
- `your-api-key-here` with your API_KEY from the server configuration

### 2. Create the Object

In Second Life or OpenSim:
1. Create a primitive object (sphere, cube, etc.)
2. Right-click the object and select "Edit"
3. Go to the "Content" tab
4. Click "New Script"
5. Delete the default script content
6. Copy and paste one of the LSL scripts
7. Save the script

### 3. Test the Object

- The object will automatically query the API on startup
- Touch the object to manually refresh the sentiment data
- Check the object's hover text or chat for status messages

## How It Works

1. **Initialization**: On startup, the script queries the API immediately
2. **Periodic Updates**: Every 12 hours, the script automatically queries the API
3. **Color Mapping**: Based on the response level (low/mid/high), sets the appropriate color
4. **Manual Refresh**: Touch the object to trigger an immediate update

## Color Levels

Each keyword has three color levels representing news activity:

- **Low**: Barely visible (low news activity for that keyword)
- **Mid**: Moderate intensity (average activity)
- **High**: Full color (high news activity)

For example, with "kindness":
- Low (<32 articles): Very pale pink
- Mid (32-96 articles): Medium pink
- High (>96 articles): Bright hot pink

## Troubleshooting

### "Error: Invalid API key"
- Check that your API_KEY in the script matches the server's API_KEY environment variable
- Ensure you've saved the script after editing

### "Error: HTTP 404"
- Verify the API_URL is correct
- Check that the keyword in the URL matches the script (e.g., "kindness" for kindness.lsl)

### "Error: HTTP 500"
- The server may be down or experiencing issues
- Check server logs for more information

### Object doesn't change color
- Ensure the object has "Glow" and "Full Bright" capabilities
- Check that the script has permission to modify object properties
- Touch the object to manually trigger a refresh

## Customization

### Change Polling Interval

Edit this line to change how often the script queries the API:

```lsl
float POLL_INTERVAL = 43200.0; // 12 hours in seconds
```

For example:
- 1 hour: `3600.0`
- 6 hours: `21600.0`
- 24 hours: `86400.0`

### Adjust Glow and Brightness

Modify the `setColor()` function:

```lsl
setColor(vector color) {
    llSetColor(color, ALL_SIDES);
    llSetLinkPrimitiveParamsFast(LINK_THIS, [
        PRIM_GLOW, ALL_SIDES, 0.5,        // Increase glow (0.0-1.0)
        PRIM_FULLBRIGHT, ALL_SIDES, TRUE  // Full brightness
    ]);
}
```

### Custom Colors

You can modify the color vectors if desired:

```lsl
vector COLOR_LOW = <1.0, 0.5, 0.5>;  // RGB values from 0.0 to 1.0
```

## Performance Notes

- Each script makes HTTP requests every 12 hours
- The API caches results for 24 hours, so frequent polling doesn't increase API costs
- LSL HTTP requests are non-blocking and won't freeze the script

## Security

- The API_KEY is stored in plain text in the script (visible to object owner)
- Use a dedicated API_KEY for LSL scripts (don't reuse production keys)
- Consider using environment-specific keys for testing vs production

## Support

For issues with:
- **LSL Scripts**: Check Second Life/OpenSim script errors
- **API Connectivity**: Verify server is running and accessible
- **Color/Logic**: See the main API README for threshold information
