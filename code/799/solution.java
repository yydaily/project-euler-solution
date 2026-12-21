import java.util.ArrayList;

class Solver {
    static int count(long k) {
        ArrayList<long[]> pairs = new ArrayList<>();
        pairs.add(new long[]{k, 1});
        long rest = (k*k+1)/2;
        for (long p = 5; rest > 1; p += 4) {
            if (p*p > rest) p = rest;
            if (rest%p != 0) continue;
            int e = 0;
            while (rest%p == 0) {
                rest /= p;
                ++e;
            }
            long a = p, b = k%p;
            while (b > p/b) {
                long r = a%b;
                a = b;
                b = r;
            }
            long u = b, v = (long)Math.sqrt(p-b*b);
            if (u*u+v*v != p) throw new ArithmeticException("Invalid factor");
            if ((k*u+v)%p != 0) v = -v;

            // Replace zero through e copies of u+iv with its conjugate.
            int size = pairs.size();
            for (int i = 0; i < size; ++i) {
                long x = pairs.get(i)[0], y = pairs.get(i)[1];
                for (int j = 0; j < e; ++j) {
                    a = (x*u+y*v)/p;
                    b = (y*u-x*v)/p;
                    x = a*u+b*v;
                    y = b*u-a*v;
                    pairs.add(new long[]{x, y});
                }
            }
        }
        int hits = 0;
        for (long[] pair : pairs) {
            long x = pair[0], y = pair[1];
            if (Math.abs(x)%6 == 5 && Math.abs(y)%6 == 5) ++hits;
        }
        return (hits+1)/2;
    }

    static long solve(int target) {
        final int cutoff = 10000, block = 200000;
        ArrayList<int[]> primes = new ArrayList<>();
        for (int p = 5; p < cutoff; p += 4) {
            boolean prime = true;
            for (int d = 3; d*d <= p; d += 2) {
                if (p%d == 0) prime = false;
            }
            if (!prime) continue;
            int r = 1;
            while ((r*r+1)%p != 0) ++r;
            int inv = p%6 == 5 ? (p+1)/6 : (5*p+1)/6;
            primes.add(new int[]{p, (1+r)*inv%p, (p+1-r)*inv%p});
        }

        long[] rest = new long[block];
        int[] ways = new int[block];
        for (int start = 1; ; start += block) {
            for (int i = 0; i < block; ++i) {
                long k = 6*(start+i)-1;
                rest[i] = (k*k+1)/2;
                ways[i] = 1;
            }
            for (int[] row : primes) {
                int p = row[0];
                for (int t = 1; t <= 2; ++t) {
                    int root = row[t];
                    for (int i = (root+p-start%p)%p; i < block; i += p) {
                        long z = rest[i]/p;
                        int factor = 2;
                        while (z%p == 0) {
                            z /= p;
                            ++factor;
                        }
                        ways[i] *= factor;
                        rest[i] = z;
                    }
                }
            }
            for (int i = 0; i < block; ++i) {
                int bound = ways[i];
                for (long z = rest[i]; z >= cutoff; z /= cutoff) bound *= 2;
                long n = start+i;
                if (bound > 2*target && count(6*n-1) > target) return n*(3*n-1)/2;
            }
        }
    }

    public static void main(String[] args) {
        System.out.println(solve(100));
    }
}
