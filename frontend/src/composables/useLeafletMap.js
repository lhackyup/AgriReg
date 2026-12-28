import { ref, nextTick } from 'vue'

export function useLeafletMap({
  currentLang,
  farms,
  selectedFarmId,
  plotForm,
  cropForm,
  showMapModal,
  activeMapPlot,
  showDrawModal,
  drawingContext,
  plots,
  parentPlotGeometry,
}) {
  function getGoogleMapsLinkForWKT(wkt) {
    if (!wkt) return null
    const match = wkt.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
    if (!match) return null
    const coordsStr = match[1]
    const pairs = coordsStr.split(',').map(pair => pair.trim().split(/\s+/))
    if (pairs.length === 0) return null
    
    let totalLat = 0
    let totalLon = 0
    let count = 0
    pairs.forEach(pair => {
      if (pair.length >= 2) {
        const lon = parseFloat(pair[0])
        const lat = parseFloat(pair[1])
        if (!isNaN(lon) && !isNaN(lat)) {
          totalLon += lon
          totalLat += lat
          count++
        }
      }
    })
    
    if (count === 0) return null
    const centerLat = totalLat / count
    const centerLon = totalLon / count
    
    return `https://www.google.com/maps/search/?api=1&query=${centerLat},${centerLon}`
  }

  let leafletMap = null
  let leafletPolygon = null

  function viewPlotMap(p) {
    activeMapPlot.value = p
    showMapModal.value = true
    nextTick(() => {
      initLeafletMap(p)
    })
  }

  function initLeafletMap(p) {
    if (leafletMap) {
      leafletMap.remove()
      leafletMap = null
    }
    
    const wkt = p.wkt_geom
    if (!wkt) return
    
    const match = wkt.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
    if (!match) return
    
    const coordsStr = match[1]
    const pairs = coordsStr.split(',').map(pair => pair.trim().split(/\s+/))
    
    const latLngs = []
    let totalLat = 0
    let totalLon = 0
    let count = 0
    
    pairs.forEach(pair => {
      if (pair.length >= 2) {
        const lon = parseFloat(pair[0])
        const lat = parseFloat(pair[1])
        if (!isNaN(lon) && !isNaN(lat)) {
          latLngs.push([lat, lon])
          totalLon += lon
          totalLat += lat
          count++
        }
      }
    })
    
    if (latLngs.length === 0) return
    
    const centerLat = totalLat / count
    const centerLon = totalLon / count
    
    // Initialize Leaflet Map
    leafletMap = L.map('leaflet-map-container').setView([centerLat, centerLon], 16)
    
    // Use Google Hybrid/Satellite View for premium map presentation
    L.tileLayer('https://mt1.google.com/vt/lyrs=y&x={x}&y={y}&z={z}', {
      maxZoom: 20,
      attribution: '© Google Maps Satellite'
    }).addTo(leafletMap)
    
    // Draw the land plot polygon
    leafletPolygon = L.polygon(latLngs, {
      color: '#2e7d32',
      fillColor: '#81c784',
      fillOpacity: 0.4,
      weight: 3
    }).addTo(leafletMap)
    
    leafletPolygon.bindPopup(`<strong>${p.name}</strong><br>${p.area_hectares} ha`).openPopup()
    
    // Draw active crops inside this plot if they have geometry
    const colors = ['#e65100', '#1565c0', '#6a1b9a', '#00838f', '#2e7d32', '#c62828']
    let colorIdx = 0
    
    getPlotCrops(p.id).forEach(c => {
      if (c.status === 'active' && c.wkt_geom) {
        const match = c.wkt_geom.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
        if (match) {
          const cropLatLngs = []
          const pairs = match[1].split(',').map(pair => pair.trim().split(/\s+/))
          pairs.forEach(pair => {
            if (pair.length >= 2) {
              const lon = parseFloat(pair[0])
              const lat = parseFloat(pair[1])
              if (!isNaN(lon) && !isNaN(lat)) {
                cropLatLngs.push([lat, lon])
              }
            }
          })
          if (cropLatLngs.length > 0) {
            const color = colors[colorIdx % colors.length]
            colorIdx++
            const cropPoly = L.polygon(cropLatLngs, {
              color: color,
              fillColor: color,
              fillOpacity: 0.35,
              weight: 2,
              dashArray: '3, 3'
            }).addTo(leafletMap)
            
            cropPoly.bindPopup(`<strong>${currentLang.value === 'it' ? 'Coltura' : 'Crop'}: ${c.crop_name}</strong><br>${c.area_hectares} ha`)
          }
        }
      }
    })

    leafletMap.fitBounds(leafletPolygon.getBounds())
  }

  function closeMapModal() {
    showMapModal.value = false
    if (leafletMap) {
      leafletMap.remove()
      leafletMap = null
    }
  }


  let leafletDrawMap = null
  let drawFeatureGroup = null
  let drawControlInstance = null
  let drawnPolygonWkt = ref('')

  function openDrawModal(context, parentWkt) {
    drawingContext.value = context
    parentPlotGeometry.value = parentWkt || ''
    drawnPolygonWkt.value = context === 'plot' ? plotForm.value.wkt_geom : cropForm.value.wkt_geom
    showDrawModal.value = true
    nextTick(() => {
      initLeafletDrawMap()
    })
  }

  function closeDrawModal() {
    showDrawModal.value = false
    if (leafletDrawMap) {
      leafletDrawMap.remove()
      leafletDrawMap = null
    }
    drawFeatureGroup = null
    drawControlInstance = null
  }

  function calculatePolygonAreaHectares(latLngs) {
    let area = 0
    const numPoints = latLngs.length
    if (numPoints < 3) return 0
    const centerLat = latLngs.reduce((sum, ll) => sum + ll.lat, 0) / numPoints
    const latToMeters = 111132.95
    const lngToMeters = 111132.95 * Math.cos(centerLat * Math.PI / 180)
    for (let i = 0; i < numPoints; i++) {
      const j = (i + 1) % numPoints
      const xi = latLngs[i].lng * lngToMeters
      const yi = latLngs[i].lat * latToMeters
      const xj = latLngs[j].lng * lngToMeters
      const yj = latLngs[j].lat * latToMeters
      area += xi * yj - xj * yi
    }
    return Math.abs(area / 2.0) / 10000.0
  }

  function initLeafletDrawMap() {
    if (leafletDrawMap) {
      leafletDrawMap.remove()
      leafletDrawMap = null
    }

    let parentLatLngs = []
    let center = [43.4720, 11.2918]
    let centerCount = 0
    let totalLat = 0
    let totalLon = 0

    if (parentPlotGeometry.value) {
      const match = parentPlotGeometry.value.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
      if (match) {
        const pairs = match[1].split(',').map(pair => pair.trim().split(/\s+/))
        pairs.forEach(pair => {
          if (pair.length >= 2) {
            const lon = parseFloat(pair[0])
            const lat = parseFloat(pair[1])
            if (!isNaN(lon) && !isNaN(lat)) {
              parentLatLngs.push([lat, lon])
              totalLat += lat
              totalLon += lon
              centerCount++
            }
          }
        })
      }
    }

    if (centerCount > 0) {
      center = [totalLat / centerCount, totalLon / centerCount]
    } else {
      if (plots.value.length > 0) {
        const firstPlotWkt = plots.value[0].wkt_geom
        if (firstPlotWkt) {
          const match = firstPlotWkt.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
          if (match) {
            const pairs = match[1].split(',').map(pair => pair.trim().split(/\s+/))
            let plotLat = 0, plotLon = 0, plotCount = 0
            pairs.forEach(pair => {
              if (pair.length >= 2) {
                const lon = parseFloat(pair[0])
                const lat = parseFloat(pair[1])
                if (!isNaN(lon) && !isNaN(lat)) {
                  plotLat += lat
                  plotLon += lon
                  plotCount++
                }
              }
            })
            if (plotCount > 0) {
              center = [plotLat / plotCount, plotLon / plotCount]
            }
          }
        }
      }
    }

    leafletDrawMap = L.map('leaflet-draw-container').setView(center, centerCount > 0 ? 17 : 13)

    L.tileLayer('https://mt1.google.com/vt/lyrs=y&x={x}&y={y}&z={z}', {
      maxZoom: 20,
      attribution: '© Google Maps Satellite'
    }).addTo(leafletDrawMap)

    if (parentLatLngs.length > 0) {
      const parentPolygon = L.polygon(parentLatLngs, {
        color: '#ffffff',
        dashArray: '5, 10',
        fill: false,
        weight: 3
      }).addTo(leafletDrawMap)
      
      leafletDrawMap.fitBounds(parentPolygon.getBounds())
    }

    drawFeatureGroup = new L.FeatureGroup().addTo(leafletDrawMap)

    const currentWkt = drawnPolygonWkt.value
    if (currentWkt) {
      const match = currentWkt.match(/POLYGON\s*\(\(([^)]+)\)\)/i)
      if (match) {
        const coords = []
        const pairs = match[1].split(',').map(pair => pair.trim().split(/\s+/))
        pairs.forEach(pair => {
          if (pair.length >= 2) {
            const lon = parseFloat(pair[0])
            const lat = parseFloat(pair[1])
            if (!isNaN(lon) && !isNaN(lat)) {
              coords.push([lat, lon])
            }
          }
        })
        if (coords.length > 0) {
          const existingPolygon = L.polygon(coords, {
            color: '#2e7d32',
            fillColor: '#81c784',
            fillOpacity: 0.4,
            weight: 3
          })
          drawFeatureGroup.addLayer(existingPolygon)
          leafletDrawMap.fitBounds(existingPolygon.getBounds())
        }
      }
    }

    drawControlInstance = new L.Control.Draw({
      edit: {
        featureGroup: drawFeatureGroup,
        remove: true
      },
      draw: {
        polygon: {
          allowIntersection: false,
          showArea: true,
          metric: true,
          shapeOptions: {
            color: '#2e7d32',
            fillColor: '#81c784',
            fillOpacity: 0.4,
            weight: 3
          }
        },
        polyline: false,
        rectangle: false,
        circle: false,
        marker: false,
        circlemarker: false
      }
    })
    
    leafletDrawMap.addControl(drawControlInstance)

    leafletDrawMap.on(L.Draw.Event.CREATED, function(e) {
      drawFeatureGroup.clearLayers()
      const layer = e.layer
      drawFeatureGroup.addLayer(layer)
    })
  }

  function applyDrawnPolygon() {
    const layers = drawFeatureGroup.getLayers()
    if (layers.length === 0) {
      alert(currentLang.value === 'it' ? 'Nessun poligono disegnato!' : 'No polygon drawn!')
      return
    }

    const layer = layers[0]
    const latLngsRaw = layer.getLatLngs()
    const latLngs = Array.isArray(latLngsRaw[0]) ? latLngsRaw[0] : latLngsRaw

    if (latLngs.length < 3) return

    const wktCoords = latLngs.map(ll => `${ll.lng.toFixed(6)} ${ll.lat.toFixed(6)}`)
    wktCoords.push(`${latLngs[0].lng.toFixed(6)} ${latLngs[0].lat.toFixed(6)}`)
    const wkt = `POLYGON((${wktCoords.join(',')}))`

    const area = calculatePolygonAreaHectares(latLngs)

    if (drawingContext.value === 'plot') {
      plotForm.value.wkt_geom = wkt
      plotForm.value.area_hectares = parseFloat(area.toFixed(4))
    } else if (drawingContext.value === 'crop') {
      cropForm.value.wkt_geom = wkt
      cropForm.value.area_hectares = parseFloat(area.toFixed(4))
    }

    closeDrawModal()
  }

  return {
    getGoogleMapsLinkForWKT,
    viewPlotMap,
    initLeafletMap,
    closeMapModal,
    openDrawModal,
    closeDrawModal,
    calculatePolygonAreaHectares,
    initLeafletDrawMap,
    applyDrawnPolygon,
  }
}
