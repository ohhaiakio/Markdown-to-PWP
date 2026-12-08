import sys
for fn in sys.argv[1:]:
    d=open(fn,'rb').read(); print('=====',fn,len(d))
    for i in range(0,0x4c,16): print('%02x'%i, d[i:i+16].hex(' '))
    off=0x4c
    while off+38 <= len(d):
        h=d[off:off+38]; f=lambda a,b: int.from_bytes(h[a:b],'big')
        print('SEG',hex(off),h.hex(' '))
        print('   num',f(4,6),'next',(f(6,8),f(8,10),f(10,12)),'prev',(f(12,14),f(14,16),f(16,18)),'y',f(20,22),'h',f(24,26),'len',f(30,32),'flags',hex(f(34,36)))
        off+=38; t=b''
        while True:
            bh=d[off:off+12]; fr=int.from_bytes(bh[8:10],'big'); b=int.from_bytes(bh[10:12],'big')
            data=d[off+12:off+256]; t+=data[:fr]+data[len(data)-b:]
            print('  blk',bh.hex(' ')); off+=256
            if bh[:4]==b'\0\0\0\0': break
        print('   TEXT',repr(t))
    print('tail',len(d)-off)
