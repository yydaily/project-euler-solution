class Solver {
    static final long mod = 1000000007;

    static long power(long x, int e) {
        long result = 1;
        while (e > 0) {
            if (e % 2 == 1) result = result*x % mod;
            x = x*x % mod;
            e /= 2;
        }
        return result;
    }

    static long solve(int n) {
        if (n < 2) return 0;
        int r = (int)Math.sqrt(n);
        int[] small = new int[r+1], large = new int[r+1];
        int[] exps = new int[2*r], counts = new int[2*r];
        int size = 0;
        for (int i = 1; i <= r; ++i) {
            small[i] = i-1;
            large[i] = n/i-1;
        }
        for (int p = 2; p <= r; ++p) {
            if (small[p] == small[p-1]) continue;
            int prev = small[p-1], end = Math.min(r, n/(p*p));
            for (int i = 1; i <= end; ++i) {
                int q = i*p;
                large[i] -= (q <= r ? large[q] : small[n/q]) - prev;
            }
            for (int i = r; i >= p*p; --i) small[i] -= small[i/p]-prev;
            int e = 0;
            for (int x = n/p; x > 0; x /= p) e += x;
            if (size == 0 || exps[size-1] != e) {
                exps[size++] = e;
            }
            ++counts[size-1];
        }

        // For p > r, the exponent in n! is exactly floor(n/p).
        int last = small[r];
        for (int e = r; e >= 1; --e) {
            if (large[e] == last) continue;
            exps[size] = e;
            counts[size++] = large[e]-last;
            last = large[e];
        }

        long total = 0;
        for (int start = 1; start <= exps[0]; ) {
            int end = exps[0];
            long ways = 1;
            for (int i = 0; i < size && exps[i] >= start; ++i) {
                int q = exps[i] / start;
                end = Math.min(end, exps[i] / q);
                ways = ways * power(q+1, counts[i]) % mod;
            }
            total = (total + (end-start+1)*(ways-1)) % mod;
            start = end + 1;
        }
        return (total + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
