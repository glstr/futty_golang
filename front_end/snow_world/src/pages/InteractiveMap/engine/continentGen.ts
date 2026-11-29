import { emptyRegion, type Region, type Stamp, type TerrainFeature } from '../data/demoMap'

function rid(prefix: string) {
  return `${prefix}_${Math.random().toString(36).slice(2, 8)}`
}

export function generateContinent(width = 900, height = 560): Region {
  const region = emptyRegion('main', '架空大陆')
  const terrain: TerrainFeature[] = []
  const landN = 4 + Math.floor(Math.random() * 3)
  for (let i = 0; i < landN; i++) {
    terrain.push({
      id: rid('land'),
      kind: i % 3 === 0 ? 'forest' : 'plain',
      shape: 'blob',
      x: 120 + Math.random() * (width - 240),
      y: 100 + Math.random() * (height - 200),
      r: 70 + Math.random() * 90,
    })
  }
  terrain.push({
    id: rid('sea'),
    kind: 'water',
    shape: 'blob',
    x: width * 0.78,
    y: height * 0.72,
    r: 120,
  })
  terrain.push({
    id: rid('snow'),
    kind: 'snow',
    shape: 'blob',
    x: width * 0.22,
    y: height * 0.22,
    r: 55,
  })
  terrain.push({
    id: rid('mt'),
    kind: 'mountain',
    shape: 'blob',
    x: width * 0.42,
    y: height * 0.28,
    r: 70,
  })
  terrain.push({
    id: rid('hills'),
    kind: 'hills',
    shape: 'blob',
    x: width * 0.58,
    y: height * 0.42,
    r: 50,
  })
  terrain.push({
    id: rid('river'),
    kind: 'river',
    shape: 'path',
    width: 12,
    points: [
      { x: 40, y: height * 0.55 },
      { x: width * 0.3, y: height * 0.48 },
      { x: width * 0.55, y: height * 0.62 },
      { x: width * 0.85, y: height * 0.5 },
    ],
  })
  region.terrain = terrain

  const cities = [
    { x: 220, y: 280, name: '王都' },
    { x: 480, y: 240, name: '港城' },
    { x: 680, y: 300, name: '边城' },
  ]
  region.places = cities.map((c, i) => ({
    id: i === 0 ? 'spawn' : rid('p'),
    name: c.name,
    x: c.x + Math.random() * 40 - 20,
    y: c.y + Math.random() * 30 - 15,
    kind: 'landmark' as const,
    desc: '生成的城池',
    fastTravel: true,
    spawn: i === 0,
  }))
  region.roads = [
    { from: region.places[0].id, to: region.places[1].id },
    { from: region.places[1].id, to: region.places[2].id },
  ]
  const stamps: Stamp[] = region.places.map((p) => ({
    id: rid('s'),
    kind: 'city',
    x: p.x,
    y: p.y - 18,
    scale: 1,
  }))
  stamps.push(
    { id: rid('s'), kind: 'peak', x: 160, y: 140, scale: 1.2 },
    { id: rid('s'), kind: 'tree', x: 360, y: 180, scale: 1 },
    { id: rid('s'), kind: 'monster', x: 560, y: 360, scale: 1 },
  )
  region.stamps = stamps
  region.labels = [{ id: rid('lb'), text: '未名大陆', x: 48, y: 48, size: 22 }]
  region.strokes = []
  region.grid = 'none'
  return region
}
