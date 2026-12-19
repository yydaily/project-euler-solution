class Solver {
    static final long MOD = 10000000000000000L;

    static long matching(long n, int k, int l) {
        int bits = 0;
        for (long t = n; t > 0; t /= 2) ++bits;
        int zero = bits * (1 << (k-1)), size = 2*zero+1;
        long[] count = new long[size], sum = new long[size];
        int exact = zero;
        long prefix = 0;
        for (int i = bits-1; i >= 0; --i) {
            int step = (1 << (i%k)) - (1 << (i%l));
            long[] next = new long[size], total = new long[size];
            for (int d = 0; d < size; ++d) {
                if (count[d] == 0 && sum[d] == 0) continue;
                for (int b = 0; b <= 1; ++b) {
                    int j = d + b*step;
                    next[j] = (next[j] + count[d]) % MOD;
                    total[j] = (total[j] + 2*sum[d] + b*count[d]) % MOD;
                }
            }
            int bit = (int)((n >> i) & 1);
            if (bit == 1) {
                ++next[exact];
                total[exact] = (total[exact] + 2*prefix) % MOD;
                exact += step;
            }
            prefix = 2*prefix + bit;
            count = next;
            sum = total;
        }
        return (sum[zero] + (exact == zero ? n : 0)) % MOD;
    }

    static long solve() {
        long ans = 0;
        for (int k = 3; k <= 6; ++k)
            for (int l = 1; l <= k-2; ++l)
                ans += matching(MOD, k, l);
        return ans % MOD;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%016d%n", solve());
    }
}
