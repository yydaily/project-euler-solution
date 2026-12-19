class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long root(long n, int k) {
        long lo = 1, hi = n+1;
        while (hi-lo > 1) {
            long mid = (lo+hi)/2, v = 1;
            int j = 0;
            for (; j < k && v <= n/mid; ++j) v *= mid;
            if (j == k) lo = mid;
            else hi = mid;
        }
        return lo;
    }

    static long solve(long n) {
        final int mod = 1000000000;
        int m = 0;
        for (long x = n; x >= 2; x /= 2) ++m;
        long[] count = new long[m+1];
        for (int i = m; i >= 1; --i) {
            count[i] = root(n, i)-1;
            for (int j = 2*i; j <= m; j += i) count[i] -= count[j];
        }
        long total = 0;
        for (int i = 1; i <= m; ++i) {
            for (int j = 1; j <= m; ++j) {
                if (gcd(i, j) != 1) continue;
                long pairs = (count[i]%mod)*(count[j]%mod);
                total += (pairs-count[i > j ? i : j]+1)%mod;
            }
        }
        return (total%mod+mod)%mod;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(1000000000000000000L));
    }
}
