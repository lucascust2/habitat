"""Build the offline concept from local extracts. Never output addresses or lot IDs."""
import collections
import gzip
import json
import math
from pathlib import Path
import statistics
import sys

import mapbox_vector_tile
import openpyxl
import pyproj
import shapefile
import shapely
from shapely.geometry import shape, box
from shapely.ops import transform

ROOT = Path(sys.argv[1])
HERE = Path(__file__).resolve().parent


def read(name):
    return json.loads((ROOT / name).read_text())


class Scene:
    def __init__(self, lon, lat, radius, epsg):
        self.to_grid = pyproj.Transformer.from_crs(4326, epsg, always_xy=True).transform
        self.x, self.y = self.to_grid(lon, lat)
        self.crop = box(self.x-radius, self.y-radius, self.x+radius, self.y+radius)
        self.out = dict(buildings=[], roads=[], green=[], water=[], names=[])
        self.radius = radius

    def coords(self, points):
        return [round(v, 1) for x, y in points for v in (x-self.x, self.y-y)]

    def building(self, poly, h, year, source, residential=False):
        if not self.crop.contains(poly.centroid) or poly.area < 18:
            return
        coords = self.coords(poly.simplify(.7).exterior.coords[:-1])
        self.out['buildings'].append([round(h, 1), year, source, coords, int(residential)])

    def streets(self, prefix):
        # OpenMapTiles uses a Web Mercator tile grid, with a bottom-left MVT origin.
        widths = dict(motorway=16, trunk=12, primary=12, secondary=10,
                      tertiary=9, minor=7, service=4, path=2)
        names = {}
        for path in sorted(ROOT.glob(prefix + "*_*.pbf")):
            a, b = map(int, path.stem.split('_'))
            tile = mapbox_vector_tile.decode(path.read_bytes())
            for layer in ['transportation','transportation_name','landcover','water']:
                if layer not in tile:
                    continue
                size = tile[layer]['extent']

                def project(x, y):
                    lon = (a + x/size) / 16384 * 360 - 180
                    lat = math.degrees(math.atan(math.sinh(math.pi * (1-2*(b+1-y/size)/16384))))
                    return self.to_grid(lon, lat)

                for f in tile[layer]['features']:
                    p = f['properties']
                    category = p.get('class')
                    if p.get('brunnel') == 'tunnel' or category == 'swimming_pool':
                        continue
                    obj = transform(project, shape(f['geometry']))
                    if not obj.intersects(self.crop):
                        continue
                    obj = obj.intersection(self.crop)
                    for g in shapely.get_parts(obj):
                        if g.is_empty:
                            continue
                        if g.geom_type == 'LineString' and category in widths:
                            points = self.coords(g.simplify(.8).coords)
                            if layer == 'transportation':
                                self.out['roads'].append([widths[category], points])
                            elif p.get('name') and g.length > 125 and widths[category]>=7:
                                name = p['name']
                                if name not in names or g.length > names[name][0]:
                                    names[name] = [g.length,points]
                        elif g.geom_type == 'Polygon' and g.area > 120 and layer in ('landcover','water'):
                            key = 'water' if layer == 'water' else 'green'
                            self.out[key].append(self.coords(g.simplify(1).exterior.coords[:-1]))
        self.out['names'] = [[n, v[1]] for n,v in sorted(names.items(),key=lambda t:-t[1][0])]


def parts(g):
    return [p for p in shapely.get_parts(g) if p.geom_type == 'Polygon']


def brooklyn():
    s = Scene(-73.9795,40.6715,630,32618)
    homes={row["bbl"].split(".")[0] for row in read("units") if float(row.get("unitsres") or 0)>0}
    lots = collections.Counter()
    for f in read('bk.geojson')['features']:
        p = f['properties']
        lots[p.get('base_bbl')]+=1
        h = float(p.get('height_roof') or 0)*.3048
        y = int(p.get('construction_year') or 0)
        for g in parts(transform(s.to_grid,shape(f['geometry']))):
            s.building(g, h if h>0 else 0, y if 1600<y<=2026 else 0, 1 if h>0 else 0, (p.get("mappluto_bbl") or p.get("base_bbl")) in homes)
    sample = []
    for r in openpyxl.load_workbook(ROOT/'bk.xlsx',read_only=True).active.iter_rows(values_only=True):
        if isinstance(r[19],(int,float)) and r[19]>=10000 and str(r[18])[:1] in ('A','B'):
            if lots['3%05d%04d'%(int(r[4]),int(r[5]))]==1:
                sample.append(r[19])
    s.out.update(count=len(sample), median=statistics.median(sample))
    s.streets("48")
    return s.out


def tax_records():
    # Only parse the block ranges used for this concept. IDs never enter the map files.
    blocks = {r[0]+r[1] for r in shapefile.Reader(str(ROOT/'lots.zip')).iterRecords()}
    values = {}
    with (ROOT/'IPTU_2026.csv').open('rb') as f:
        for n in (7, 8, 9, 10, 11, 43, 44, 45, 46):
            f.seek(n*10000000-800)
            for line in f.read(10001601).splitlines()[1:-1]:
                if line[:6].decode('ascii', errors='ignore') not in blocks:
                    continue
                r = line.decode('utf-8', errors='replace').split(';')
                if len(r)==29 and r[20].isdigit() and r[19].isdigit() and r[0][:10].isdigit():
                    values[r[0][:10]] = [r[4][:2], int(r[20]), int(r[19]), r[16], r[22][:15]]
    return values


def pinheiros():
    s = Scene(-46.688,-23.566,1020,31983)
    stats=collections.defaultdict(list)
    homes=set()
    for key,(condo,floors,year,area,use) in tax_records().items():
        lot = key[:6]+('0000'+condo if condo!='00' else key[6:]+'00')
        if 0<floors<85:
            stats[lot].append((floors,year))
            if use.startswith(("Apartamento em","Resid","Flat residencia","Loja e resid")):
                homes.add(lot)
    polys, info = [], []
    for sr in shapefile.Reader(str(ROOT/'lots.zip')).iterShapeRecords():
        lot = ''.join(sr.record[:4])
        g = shape(sr.shape.__geo_interface__)
        if lot in stats and s.crop.intersects(g):
            polys.append(g)
            levels, year = zip(*stats[lot])
            info.append((statistics.median_low(levels),statistics.median_low(year),lot in homes))
    tree = shapely.STRtree(polys)
    found = collections.defaultdict(list)
    with gzip.open(ROOT/'sp.gz') as rows:
        for line in rows:
            if b'-46.6' not in line and b'-46.7' not in line:
                continue
            fields = line.partition(b'[[[')[2].partition(b']')[0].split(b',')
            if len(fields)!=2:
                continue
            lon, lat=map(float,fields)
            if not (-46.71<lon<-46.67 and -23.59<lat<-23.54):
                continue
            for g in parts(transform(s.to_grid,shape(json.loads(line)['geometry']))):
                if not s.crop.contains(g.centroid) or g.area<18:
                    continue
                matches=tree.query(g.centroid,predicate='within')
                if len(matches)==1:
                    found[matches[0]].append(g)
                else:
                    s.building(g,0,0,0)
    for index,group in found.items():
        levels,year,residential=info[index]
        for i,g in enumerate(sorted(group,key=lambda p:-p.area)):
            if i:
                s.building(g,0,0,0)
            else:
                s.building(g,levels*3,year if 1700<year<=2026 else 0,2 if len(group)==1 else 3,residential)
    sample=[]
    book=openpyxl.load_workbook(ROOT/'mirror.xlsx',read_only=True)
    for sheet in book.worksheets[:8]:
        for r in sheet.iter_rows(min_row=2,values_only=True):
            if (len(r)>24 and str(r[4]).strip().upper()=='PINHEIROS'
                    and str(r[7]).startswith('1.') and r[11]==100 and
                    'apartamento' in str(r[24]).lower() and float(r[8] or 0)>10000):
                sample.append(float(r[8]))
    s.out.update(count=len(sample), median=statistics.median(sample))
    s.streets("60")
    return s.out


for name,build in [('brooklyn',brooklyn),('pinheiros',pinheiros)]:
    scene=build()
    print(name,scene['count'],scene['median'],len(scene['roads']),len(scene['names']),
          collections.Counter(b[2] for b in scene['buildings']),flush=True)
    (HERE/(name+'.js')).write_text('const '+name+' = '+json.dumps(scene,separators=(',',':'))+';\n')
