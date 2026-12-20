class Solver {
    static int chiSum(long x) {
        return (int) (((x + 1) / 2) & 1);
    }

    static long solve(long n) {
        final long mod = 1000000007;
        int limit = (int) Math.min(n, 20000000);
        int[] m = new int[limit + 1];
        for (int j = 1; j <= limit; j += 2) m[j] = 1;
        for (int p = 3; p <= limit; p += 2) {
            if (m[p] != 1) continue;
            for (int j = p; j <= limit; j += 2 * p) m[j] *= -p;
            long square = (long) p * p;
            for (long j = square; j <= limit; j += 2 * square) m[(int) j] = 0;
        }
        for (int j = 1; j <= limit; ++j) {
            int value = m[j] > 0 ? 1 : (m[j] < 0 ? -1 : 0);
            m[j] = m[j - 1] + (j % 4 == 1 ? value : -value);
        }

        // Store M(n/i) only for arguments above the sieve limit.
        int size = (int) (n / (limit + 1));
        long[] large = new long[size + 1];
        for (int i = size; i >= 1; --i) {
            long x = n / i;
            int s = (int) Math.sqrt(x);
            long total = 1 + m[s] * chiSum(s);
            for (int j = 1; j <= s; j += 2) {
                long q = x / j;
                if (j > 1) {
                    long v = q <= limit ? m[(int) q] : large[i * j];
                    total += j % 4 == 3 ? v : -v;
                }
                total -= (m[j] - m[j - 1]) * chiSum(q);
            }
            large[i] = total;
        }

        int r = (int) Math.sqrt(n);
        long ans = 0;
        for (int i = 1; i <= r; ++i) {
            long q = n / i;
            long v = q <= limit ? m[(int) q] : large[i];
            long t = (q % mod) * (q % mod + 1) / 2 % mod;
            ans += (m[i] - m[i - 1]) * (t * t % mod);
            ans += (v - m[r]) % mod * ((long) i * i * i % mod) % mod;
        }
        return (ans % mod + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
