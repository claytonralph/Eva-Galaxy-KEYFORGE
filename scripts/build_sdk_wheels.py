from pathlib import Path
import hashlib,zipfile,stat,csv,io,base64
ROOT=Path(__file__).resolve().parents[1]
DIST='eva_genesis_keyforge'; VERSION='1.0.0rc2'; INFO=f'{DIST}-{VERSION}.dist-info'
def build(output):
    output=Path(output);output.mkdir(parents=True,exist_ok=True)
    for tag,engine in [('linux_x86_64','linux-amd64/keyforge'),('win_amd64','windows-amd64/keyforge.exe')]:
        files={f'{DIST}/__init__.py':b'"""Experimental disposable-use SDK."""\nfrom .nexus.client import Keyforge, EngineError\n__version__ = "1.0.0rc2"\n'}
        for rel in ['nexus/__init__.py','nexus/client.py','nexus/transport.py','fixtures/axiom-hypothetical.json','fixtures/axiom-resource-hypothetical.json','bin/'+engine]:
            files[f'{DIST}/{rel}']=(ROOT/rel).read_bytes()
        for rel in ['Go-LICENSE.txt','Go-PATENTS.txt']:
            files[f'{INFO}/licenses/{rel}']=(ROOT/'docs/licenses'/rel).read_bytes()
        for rel in ['LICENSE','NOTICE']:
            files[f'{INFO}/licenses/{rel}']=(ROOT/rel).read_bytes()
        files[f'{INFO}/METADATA']=(f'Metadata-Version: 2.4\nName: eva-genesis-keyforge\nVersion: {VERSION}\nSummary: VTM Labs experimental disposable-use SDK\nRequires-Python: >=3.13,<3.14\nLicense-Expression: Apache-2.0 AND BSD-3-Clause\nLicense-File: Go-LICENSE.txt\nLicense-File: Go-PATENTS.txt\nLicense-File: LICENSE\nLicense-File: NOTICE\nClassifier: Development Status :: 3 - Alpha\n\nExperimental OS and supplemental CPU/hardware test-material SDK. No production use or real secrets. See NOTICE for the proposed release terms.\n').encode()
        files[f'{INFO}/WHEEL']=(f'Wheel-Version: 1.0\nGenerator: vtm-keyforge-wheel-builder\nRoot-Is-Purelib: false\nTag: py3-none-{tag}\n').encode()
        records=io.StringIO(newline=''); writer=csv.writer(records,lineterminator='\n')
        for name,data in sorted(files.items()):writer.writerow([name,'sha256='+base64.urlsafe_b64encode(hashlib.sha256(data).digest()).rstrip(b'=').decode(),len(data)])
        writer.writerow([f'{INFO}/RECORD','','']);files[f'{INFO}/RECORD']=records.getvalue().encode()
        path=output/f'{DIST}-{VERSION}-py3-none-{tag}.whl'
        with zipfile.ZipFile(path,'w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as z:
            for name,data in sorted(files.items()):
                i=zipfile.ZipInfo(name,(2026,12,9,0,0,0));i.create_system=3;i.external_attr=(stat.S_IFREG | (0o755 if name.endswith('/bin/'+engine) else 0o644))<<16;i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,data,compress_type=zipfile.ZIP_DEFLATED,compresslevel=9)
        print(path)
if __name__=='__main__':
    import sys
    if len(sys.argv)!=2:raise SystemExit('Usage: python -B scripts/build_sdk_wheels.py OUTPUT_DIRECTORY_OUTSIDE_SOURCE')
    build(sys.argv[1])
