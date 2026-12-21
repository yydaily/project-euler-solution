import java.util.Arrays;
class Solver {
    static final int cut = 25000000;

    static long inverse(long a, long n) {
        long x = 1, y = 0, b = n;
        while (b > 0) {
            long q = a/b, r = a-q*b, t = x-q*y;
            a = b;
            b = r;
            x = y;
            y = t;
        }
        return (x+n)%n;
    }

    // The denominator is odd and every prime factor is 1 modulo 4.
    static int mobius(long x) {
        int sign = 1;
        for (long p = 5; p*p <= x; p += 4) {
            if (x%p != 0) continue;
            x /= p;
            if (x%p == 0) return 0;
            sign = -sign;
        }
        return x > 1 ? -sign : sign;
    }

    static long solve(long n) {
        int side = (int)(n/cut+1), bound = side*side;
        int size = Math.max(cut,bound);
        byte[] mu = new byte[cut+1];
        Arrays.fill(mu, (byte)1);
        boolean[] composite = new boolean[size+1], skip = new boolean[bound+1];
        for (int p = 3; p <= size; p += 2) {
            if (composite[p]) continue;
            if (p <= size/p) {
                for (int j = p*p; j <= size; j += 2*p) composite[j] = true;
                for (int j = p*p; j <= cut; j += 2*p*p) mu[j] = 0;
            }
            if (p%4 == 3) {
                for (int j = p; j <= bound; j += p) skip[j] = true;
            } else {
                for (int j = p; j <= cut; j += 2*p) mu[j] = (byte)-mu[j];
            }
        }

        long total = n;
        for (int u = 2; u*u < cut; ++u) {
            for (int v = 1+u%2; v < u; v += 2) {
                int d = u*u+v*v;
                if (d > cut) break;
                if (mu[d] == 0) continue;
                long r = v*inverse(u,d)%d;
                long h = (r*r+1)/d*r%d;
                long root = r+d*((h+h%2*d)/2);
                long square = (long)d*d;
                long hits = 2*(n/square), rem = n%square;
                if (root <= rem) ++hits;
                if (square-root <= rem) ++hits;
                total += mu[d]*hits;
            }
        }

        // Convergents of sqrt(m) with norm -1.
        for (int m = 2; m <= bound; ++m) {
            if (skip[m] || m%4 == 0) continue;
            int s = (int)Math.sqrt(m);
            if (s*s == m) continue;
            int a = s, b = 0, c = 1;
            long x0 = 1, x = s, y0 = 0, y = 1;
            boolean negative = true;
            while (x <= n) {
                b = c*a-b;
                c = (m-b*b)/c;
                if (c == 1 && negative && y > cut) total += mobius(y);
                a = (s+b)/c;
                long nx = a*x+x0, ny = a*y+y0;
                x0 = x;
                x = nx;
                y0 = y;
                y = ny;
                negative = !negative;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(123567101113L));
    }
}
