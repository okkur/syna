+++
fragment = "content"
weight = 111
+++

<details><summary>Code (index.md)</summary>

```
+++
fragment = "hero"
#disabled = true
date = "2016-09-07"
weight = 110
background = "secondary"
particles = true
#parallax = true # Default is false

#title_page = true # Default is false
title = "Syna Theme"
subtitle = "Showcase your next project"

[background_asset]
  image = "header.jpg"

[asset]
  image = "logo.svg"
  width = "500px" # optional - will default to image width
  #height = "150px" # optional - will default to image height

[[buttons]]
  text = "Button"
  url = "#docs"
  color = "info" # primary, secondary, success, danger, warning, info, light, dark, link - default: primary

[[buttons]]
  text = "Download"
  url = "https://syna.okkur.org/releases"
  color = "primary"

[[buttons]]
  text = "Button"
  url = "#docs"
  color = "success"
+++
```
</details>

<details><summary>Particles (config.json)</summary>

```json
{
  "fpsLimit": 60,
  "pauseOnBlur": true,
  "pauseOnOutsideViewport": true,
  "particles": {
    "number": {
      "value": 70,
      "density": {
        "enable": true,
        "width": 800,
        "height": 1000
      }
    },
    "color": {
      "value": "#ffffff"
    },
    "shape": {
      "type": ["circle", "polygon", "star"],
      "options": {
        "polygon": { "sides": 6 },
        "star": { "sides": 5 }
      }
    },
    "opacity": {
      "value": { "min": 0.25, "max": 0.65 },
      "animation": {
        "enable": true,
        "speed": 0.8,
        "sync": false
      }
    },
    "size": {
      "value": { "min": 1, "max": 4 }
    },
    "links": {
      "enable": true,
      "distance": 150,
      "color": "#ffffff",
      "opacity": 0.4,
      "width": 1
    },
    "move": {
      "enable": true,
      "speed": 1.6,
      "direction": "none",
      "outModes": { "default": "out" }
    }
  },
  "interactivity": {
    "detectsOn": "canvas",
    "events": {
      "onHover": {
        "enable": true,
        "mode": "grab",
        "parallax": {
          "enable": true,
          "force": 35,
          "smooth": 15
        }
      },
      "onClick": {
        "enable": true,
        "mode": "push"
      },
      "resize": {
        "enable": true
      }
    },
    "modes": {
      "grab": {
        "distance": 180,
        "links": { "opacity": 0.8 }
      },
      "push": {
        "quantity": 3
      }
    }
  },
  "responsive": [
    {
      "maxWidth": 768,
      "options": {
        "fpsLimit": 30,
        "particles": {
          "number": { "value": 30 },
          "links": { "distance": 100 }
        },
        "interactivity": {
          "events": {
            "onHover": {
              "parallax": { "enable": false }
            }
          }
        }
      }
    }
  ]
}
```
</details>
