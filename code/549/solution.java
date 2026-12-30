class Solver {
    static long subtotal(int n, int x, int need, int start, int[] primes,
                         int[][] cost, long[] small, long[] large, int[] count) {
        long total = need;
        int last = primes[start-1];
        if (x <= last) return total;
        int root = (int)Math.sqrt(x);
        // A prime above sqrt(x) is necessarily the final factor.
        int low = Math.max(last, root);
        int mid = Math.min(x, Math.max(low, need));
        long sx = x < small.length ? small[x] : large[n/x];
        total += sx - small[mid] + (long)need*(count[mid]-count[low]);
        for (int i = start; i < primes.length && primes[i] <= root; ++i) {
            int p = primes[i], e = 1;
            for (int q = x/p; q > 0; q /= p, ++e)
                total += subtotal(n, q, Math.max(need, cost[p][e]), i+1,
                                  primes, cost, small, large, count);
        }
        return total;
    }

    static long solve(int n) {
        if (n < 2) return 0;
        int root = (int)Math.sqrt(n);
        int[][] cost = new int[root+1][28];
        int[] primes = new int[root+1], count = new int[root+1];
        primes[0] = 1;
        int size = 0;
        long[] small = new long[root+1], large = new long[root+1];
        for (int i = 1; i <= root; ++i) {
            long x = n/i;
            small[i] = (long)i*(i+1)/2-1;
            large[i] = x*(x+1)/2-1;
        }
        for (int p = 2; p <= root; ++p) {
            count[p] = count[p-1];
            if (small[p] == small[p-1]) continue;
            primes[++size] = p;
            ++count[p];
            // Sieve prime sums at all small arguments and all quotients n/i.
            long base = small[p-1];
            int end = Math.min(root, n/(p*p));
            for (int i = 1; i <= end; ++i) {
                int j = i*p;
                long s = j <= root ? large[j] : small[n/j];
                large[i] -= p*(s-base);
            }
            for (int i = root; i >= p*p; --i)
                small[i] -= p*(small[i/p]-base);

            // At m = j*p the exponent in m! rises by 1+v_p(j).
            int power = 1, e = 0;
            for (int j = 1; power <= n/p; ++j) {
                int t = j;
                while (power <= n/p) {
                    power *= p;
                    cost[p][++e] = j*p;
                    if (t%p != 0) break;
                    t /= p;
                }
            }
        }
        return subtotal(n, n, 0, 1, java.util.Arrays.copyOf(primes, size+1), cost, small, large, count);
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
