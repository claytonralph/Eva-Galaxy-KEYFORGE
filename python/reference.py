"""Independent public-only reference. No secret generation or output writer."""
import hashlib,json,pathlib,unittest,sys

def unpack(h,n):
    b=bytes.fromhex(h)
    if not 0<n<=9215 or len(b)!=(n+7)//8 or int.from_bytes(b,'big') & ((1<<((-n)%8))-1): raise ValueError('noncanonical')
    return [int(c) for x in b for c in f'{x:08b}'][:n]
def toeplitz(x,s,k):
    if not 0<len(x)<=8192 or not 1<=k<=1024 or len(s)!=len(x)+k-1: raise ValueError('length')
    matrix=[list(reversed(s[r:r+len(x)])) for r in range(k)]
    return [sum(a*b for a,b in zip(row,x))%2 for row in matrix]
def joint(xs,ss,k):
    if not 2<=len(xs)<=8 or len(xs)!=len(ss): raise ValueError('source count')
    return [sum(col)%2 for col in zip(*(toeplitz(x,s,k) for x,s in zip(xs,ss)))]
def pack(x):
    return bytes(int(''.join(map(str,x[i:i+8])).ljust(8,'0'),2) for i in range(0,len(x),8)).hex()
def public(label,n):
    return b''.join(hashlib.sha256(b'KEYFORGE PUBLIC v1:'+label.encode()+b':'+i.to_bytes(4,'big')).digest() for i in range((n+31)//32))[:n]
def make_vectors():
    cases=[]
    for ns,k in [([3,5],2),([8,13],7),([1,4,9],9),([256,257],256),([512,519],512),([4096,4096],1024)]:
        xs=[];ss=[]
        for i,n in enumerate(ns):
            x=[int(c) for v in public(f'x{i}-{n}',(n+7)//8) for c in f'{v:08b}'][:n]
            s=[int(c) for v in public(f's{i}-{k}',(n+k+6)//8) for c in f'{v:08b}'][:n+k-1]
            xs.append({'N':n,'hex':pack(x)});ss.append({'N':len(s),'hex':pack(s)})
        cases.append({'label':'TEST ONLY','k':k,'x':xs,'seeds':ss,'expected':pack(joint([unpack(z['hex'],z['N']) for z in xs],[unpack(z['hex'],z['N']) for z in ss],k))})
    return cases
class ReferenceTests(unittest.TestCase):
    def test_vectors(self):
        stored=json.loads((pathlib.Path(__file__).parent.parent/'fixtures/vectors.json').read_text());self.assertEqual(stored,make_vectors())
    def test_bad_padding(self):
        with self.assertRaises(ValueError): unpack('ff',3)
    def test_shared_seed(self):
        self.assertEqual(joint([[1,0],[1,0]],[[1,1,1],[1,1,1]],2),[0,0])
if __name__=='__main__':
    if sys.argv[1:]==['--generate-fixtures']: print(json.dumps(make_vectors(),indent=2))
    else: unittest.main()
