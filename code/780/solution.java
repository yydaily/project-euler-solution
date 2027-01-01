class Solver {
    static final long MOD = 1000000007;
    static final long P = 708158977, Q = 408855776;

    static long divisorSum(long n) {
        long sum = 0, i = 1;
        for (; i*i <= n; ++i) sum += n/i;
        return 2*sum - (i-1)*(i-1);
    }

    // Sum floor(P*c*i/Q) over 1 <= i <= n.
    static long floors(long n, long c) {
        ++n;
        long a = P*c, b = 0, m = Q, total = 0;
        while (true) {
            total += n*(n-1)/2*(a/m) + n*(b/m);
            a %= m;
            b %= m;
            long y = a*n + b;
            if (y < m) return total;
            n = y/m;
            b = y%m;
            long tmp = a;
            a = m;
            m = tmp;
        }
    }

    static long strips(long m) {
        long limit = m*Q/P;
        int r = (int)Math.sqrt((double)limit);
        int[] mu = new int[r+2];
        mu[1] = 1;
        for (int i = 1; i <= r; ++i)
            for (int j = 2*i; j <= r; j += i) mu[j] -= mu[i];
        long total = 0;
        for (int h = 1; h <= r; ++h) {
            if (mu[h] == 0) continue;
            for (long g = 1; g <= r/h; ++g) {
                long t = limit/(g*g*h*h);
                for (long a = 1; a*a <= t; ++a) {
                    long c = g*h*h*a, last = t/a;
                    long count = 2*(last-a)+1;
                    long weight = 2*(floors(last,c)-floors(a-1,c)) - P*c*a/Q;
                    total += mu[h]*(count*(m/g)-weight);
                }
            }
        }
        return total;
    }

    static long correction(long x) {
        int small = (int)Math.sqrt((double)x);
        long[] cache = new long[small+1];
        for (int i = 1; i <= small; ++i) cache[i] = divisorSum(i);
        int[] blocked = new int[small+1];
        long total = divisorSum(x);
        for (int v = 1; 3L*v*v < x; ++v) {
            // Mark all numbers sharing a prime with this row, using v as the stamp.
            int w = v;
            for (int d = 2; w > 1; ++d) {
                if (d*d > w) d = w;
                if (w%d != 0) continue;
                for (int j = v+d; j <= small; j += d) blocked[j] = v;
                while (w%d == 0) w /= d;
            }
            for (long u = v+1; u*u+u*v+v*v <= x; ++u) {
                if ((u-v)%3 == 0 || blocked[(int)u] == v) continue;
                long k = x/(u*u+u*v+v*v);
                total += 2*(k <= small ? cache[(int)k] : divisorSum(k));
            }
        }
        return total;
    }

    static long solve(long n) {
        long m = n/2;
        long result = 2*divisorSum(m) + 4*(strips(m)%MOD - correction(n/4));
        return (result%MOD + MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000));
    }
}
