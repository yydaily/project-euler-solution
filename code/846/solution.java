import java.util.*;
class Solver {
    static class Paths { long count = 1, inside = 0; }

    static long inverse(long a, long n) {
        long x = 1, y = 0, b = n;
        while (b > 0) {
            long q = a/b;
            long r = a-q*b, t = x-q*y;
            a = b;
            b = r;
            x = y;
            y = t;
        }
        return a == 1 ? (x+n)%n : 0;
    }

    static long solve(int n) {
        boolean[] allowed = new boolean[n+1], composite = new boolean[n+1];
        allowed[1] = allowed[2] = true;
        for (long p = 3; p <= n; p += 2) {
            if (composite[(int)(p)]) continue;
            for (long j = p*p; j <= n; j += 2*p) composite[(int)(j)] = true;
            if (p%4 != 1) continue;
            for (long v = p; v <= n; v *= p) {
                allowed[(int)(v)] = true;
                if (2*v <= n) allowed[(int)(2*v)] = true;
            }
        }
        TreeMap<Long,long[]> triangles = new TreeMap<>(Collections.reverseOrder());
        for (long u = 1; u*u <= n; ++u) {
            for (long w = 1; w < u && u*u+w*w <= n; ++w) {
                long v = u*u+w*w;
                if (allowed[(int)(v)]) {
                    long r = w*inverse(u,v)%v;
                    if (r == 0) continue;
                    if (r > v-r) r = v-r;
                    long a = (r*r+1)/v, b = ((v-r)*(v-r)+1)/v;
                    if (allowed[(int)a] && allowed[(int)b])
                        triangles.put(v, new long[]{a,b});
                }
            }
        }
        Map<Long,Paths> paths = new HashMap<>();
        long total = 0;
        for (Map.Entry<Long,long[]> entry : triangles.entrySet()) {
            long v = entry.getKey(), a = entry.getValue()[0], b = entry.getValue()[1];
            // Each key encodes an edge with its smaller endpoint first.
            Paths x = paths.getOrDefault(a*n+v, new Paths());
            Paths y = paths.getOrDefault(b*n+v, new Paths());
            Paths z = paths.computeIfAbsent(a*n+b, key -> new Paths());
            long count = x.count*y.count;
            long inside = x.count*y.inside+y.count*x.inside+v*count;
            total += z.count*inside+count*(z.inside+(a+b)*z.count);
            z.count += count;
            z.inside += inside;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
