"""Replace only audited Python modules in the original PyInstaller archives.
Existing platform bootloader, all unrelated module blobs and runtime files retained.
Run with CPython 3.13 and PyInstaller 6.22.3.
"""
from pathlib import Path
import hashlib, importlib.util, marshal, struct, sys, zlib, json
from PyInstaller.archive.readers import CArchiveReader
from PyInstaller.archive.writers import CArchiveWriter
sha=lambda b:hashlib.sha256(b).hexdigest()
root=Path(__file__).resolve().parents[1]
replacements={'nexus.app':'nexus/app.py','nexus.client':'nexus/client.py','scripts.nexus_gui_test':'scripts/nexus_gui_test.py'}
def repack(exe):
    exe=Path(exe); old=exe.read_bytes(); ar=CArchiveReader(str(exe)); orig=ar.extract('PYZ.pyz')
    assert orig[:4]==b'PYZ\0' and orig[4:8]==importlib.util.MAGIC_NUMBER
    start=struct.unpack('!i',orig[8:12])[0]; entries=marshal.loads(orig[start:]); assert isinstance(entries,list)
    new=bytearray(orig[:17]); toc=[]; changes={}
    for name,(kind,off,n) in entries:
        blob=orig[off:off+n]
        if name in replacements:
            code=compile((root/replacements[name]).read_bytes(),replacements[name],'exec',dont_inherit=True,optimize=0)
            b=zlib.compress(marshal.dumps(code),6); changes[name]={'old':sha(blob),'new':sha(b)};blob=b
        toc.append((name,(kind,len(new),len(blob))));new.extend(blob)
    assert set(changes)==set(replacements)
    new[8:12]=struct.pack('!i',len(new));new.extend(marshal.dumps(toc));new=bytes(new)
    assert ar.options==["pyi-contents-directory _internal"]
    assert old[:4]==b"\x7fELF" or ar._end_offset==len(old)
    cookie=struct.unpack(ar._COOKIE_FORMAT,old[ar._end_offset-ar._COOKIE_LENGTH:ar._end_offset]); assert cookie[4]==313
    archive=bytearray(); ctoc=[(0,0,0,0,"o",name) for name in ar.options]
    for name,(off,n,uncomp,comp,typ) in ar.toc.items():
        data=old[ar._start_offset+off:ar._start_offset+off+n]
        if name=='PYZ.pyz':
            data=zlib.compress(new,6) if comp else new;uncomp=len(new)
        ctoc.append((len(archive),len(data),uncomp,comp,typ,name));archive.extend(data)
    tab=CArchiveWriter._serialize_toc(ctoc); cookie=struct.pack(ar._COOKIE_FORMAT,cookie[0],len(archive)+len(tab)+ar._COOKIE_LENGTH,len(archive),len(tab),cookie[4],cookie[5])
    output=bytearray(old[:ar._start_offset]+archive+tab+cookie)
    if old[:4]==b'\x7fELF':
        assert old[4:6]==b'\x02\x01' # ELF64 little-endian
        old_shoff=struct.unpack_from('<Q',old,40)[0]
        shentsize,shnum,shstr=struct.unpack_from('<HHH',old,58)
        assert shentsize==64 and old_shoff+shentsize*shnum==len(old)
        delta=len(output)-ar._end_offset
        pad=(-delta)%8; shift=delta+pad
        output.extend(b'\0'*pad);output.extend(old[ar._end_offset:]);new_shoff=old_shoff+shift
        struct.pack_into('<Q',output,40,new_shoff)
        for i in range(shnum):
            pos=new_shoff+i*shentsize
            off,size=struct.unpack_from('<QQ',output,pos+24)
            if off==ar._start_offset and size==ar._end_offset-ar._start_offset:struct.pack_into('<Q',output,pos+32,size+delta)
            elif off>=ar._end_offset:struct.pack_into('<Q',output,pos+24,off+shift)
    output=bytes(output);exe.write_bytes(output)
    r=CArchiveReader(str(exe));assert set(r.toc)==set(ar.toc) and r._start_offset==ar._start_offset
    assert r.options==ar.options
    assert (output[:40]+output[48:r._start_offset] if old[:4]==b"\x7fELF" else output[:r._start_offset])==(old[:40]+old[48:ar._start_offset] if old[:4]==b"\x7fELF" else old[:ar._start_offset])
    for name,(off,n,uncomp,comp,typ) in ar.toc.items():
        if name=='PYZ.pyz':continue
        a,b,*_=r.toc[name];assert output[r._start_offset+a:r._start_offset+a+b]==old[ar._start_offset+off:ar._start_offset+off+n]
    parsed=r.extract('PYZ.pyz');assert parsed==new
    nd=dict(marshal.loads(parsed[struct.unpack('!i',parsed[8:12])[0]:])); assert set(nd)==set(dict(entries))
    for name,(kind,off,n) in entries:
        k,a,b=nd[name];assert kind==k
        if name not in replacements:assert orig[off:off+n]==parsed[a:a+b]
        else:assert marshal.loads(zlib.decompress(parsed[a:a+b]))==compile((root/replacements[name]).read_bytes(),replacements[name],'exec',dont_inherit=True,optimize=0)
    return {'exe':str(exe),'original_sha256':sha(old),'new_sha256':sha(output),'unchanged_carchive_entries':len(ar.toc)-1,'unchanged_pyz_entries':len(entries)-len(changes),'changed_modules':changes}
if __name__=='__main__':print(json.dumps([repack(x) for x in sys.argv[1:]],indent=2))
