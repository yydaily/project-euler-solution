class Solver {
    static final long n = 1000000000000L;
    static final int r = 1000000;
    static long[] small = new long[r+1], large = new long[r+1];
    static int[] primes = new int[r];
    static int size;

    static void tables() {
        size = 0;
        for (int i = 1; i <= r; ++i) {
            small[i] = i-1;
            large[i] = n/i-1;
        }
        for (int p = 2; p <= r; ++p) {
            if (small[p] == small[p-1]) continue;
            long prev = small[p-1];
            primes[size++] = p;
            int end = (int)Math.min(r, n/((long)p*p));
            int mid = Math.min(end, r/p);
            for (int i = 1; i <= mid; ++i) large[i] -= large[i*p]-prev;
            long q = n/p;
            for (int i = mid+1; i <= end; ++i) large[i] -= small[(int)(q/i)]-prev;
            for (int v = r; v >= (long)p*p; --v) small[v] -= small[v/p]-prev;
        }
    }

    static long count(long left, int start, int ways) {
        long total = 0;
        // Count all choices of a final prime of exponent one at once.
        if (4 <= ways*2 && ways*2 <= 20) {
            long pi = left <= r ? small[(int)left] : large[(int)(n/left)];
            if (pi > start) total = pi-start;
        }
        for (int i = start; i < size; ++i) {
            int p = primes[i];
            if ((long)p*p > left) break;
            long q = left/p;
            // For p^3 > left only p^2 and p times one larger prime remain.
            if (q < (long)p*p) {
                if (4 <= ways*2 && ways*2 <= 20) ++total;
                if (4 <= ways*4 && ways*4 <= 20) {
                    long pi = q <= r ? small[(int)q] : large[(int)(n/q)];
                    total += pi-i-1;
                }
                continue;
            }
            for (int e = 1; q > 0; ++e, q /= p) {
                int w = ways*(e+e%2);
                if (w > 20) break;
                if (e > 1 && w >= 4) ++total;
                if (w*2 <= 20 && q > p) total += count(q,i+1,w);
            }
        }
        return total;
    }

    static long solve() {
        tables();
        return count(n,0,1);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
