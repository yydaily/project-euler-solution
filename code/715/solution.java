class Solver {
    static int chiSum(long x) {
        return (int) (((x + 1) / 2) & 1);
    }

    static long solve(long n) {
        final long mod = 1000000007;
        int limit = (int) Math.min(n, 20000000);
        int odd = (limit+1)/2;
        int[] m = new int[odd+1];
        java.util.Arrays.fill(m, 1);
        m[0] = 0;
        for (int p = 3; p*p <= limit; p += 2) {
            if (m[(p+1)/2] != 1) continue;
            for (int k = (p+1)/2; k <= odd; k += p) m[k] *= -p;
            for (int k = (p*p+1)/2; k <= odd; k += p*p) m[k] = 0;
        }
        for (int k = 1; k <= odd; ++k) {
            int value = m[k] > 0 ? 1 : (m[k] < 0 ? -1 : 0);
            // Any missing prime exceeds sqrt(limit) and occurs only once.
            if (Math.abs(m[k]) != 2*k-1) value = -value;
            m[k] = m[k-1] + (k%2 == 1 ? value : -value);
        }

        // Store M(n/i) only for arguments above the sieve limit.
        int size = (int) (n / (limit + 1));
        long[] large = new long[size + 1];
        for (int i = size; i >= 1; --i) {
            long x = n / i;
            int s = (int) Math.sqrt(x);
            int count = (s+1)/2;
            long total = 1 + m[count] * chiSum(s);
            for (int k = 1; k <= count; ++k) {
                int j = 2*k-1;
                long q = x / j;
                if (k > 1) {
                    long v = q <= limit ? m[(int)(q+1)/2] : large[i*j];
                    total += k%2 == 1 ? -v : v;
                }
                total -= (m[k]-m[k-1]) * chiSum(q);
            }
            large[i] = total;
        }

        int r = (int) Math.sqrt(n);
        long ans = 0;
        for (int i = 1; i <= r; ++i) {
            long q = n / i;
            long v = q <= limit ? m[(int)(q+1)/2] : large[i];
            long t = (q % mod) * (q % mod + 1) / 2 % mod;
            ans += (m[(i+1)/2] - m[i/2]) * (t * t % mod);
            ans += (v - m[(r+1)/2]) % mod * ((long) i * i * i % mod) % mod;
        }
        return (ans % mod + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
