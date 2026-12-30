class Solver {
    static int power(int p, int k) {
        int base = p%10007;
        if (base == 0) return 0;
        int value = 1;
        for (k %= 10006; k > 0; k >>= 1) {
            if ((k & 1) != 0) value = value*base%10007;
            base = base*base%10007;
        }
        return value;
    }

    static long twiceSum(int n, int width) {
        int limit = 18*n+100;
        final int block = 1 << 16;
        int low = 3, high = 3;
        boolean[] composite = new boolean[block];
        int[] primes = new int[(int)Math.sqrt(limit)+1];
        int count = 0;
        for (int d = 3; d*d < limit; d += 2) {
            if (composite[d/2]) continue;
            primes[count++] = d;
            for (int j = d*d/2; j < block; j += d) composite[j] = true;
        }

        int[] prefix = new int[n/10000+2], window = new int[width], freq = new int[20013];
        int rank = (width-1)/2, median = 0, below = 0, p = 2;
        long total = 0;
        for (int k = 1; k <= n; ++k) {
            if (k > 1) {
                p = k == 2 ? 3 : p+2;
                while (p < limit) {
                    if (p == high) {
                        // Reuse the odd sieve for the next block.
                        low = p;
                        high = low+2*block;
                        java.util.Arrays.fill(composite, false);
                        for (int i = 0; i < count; i++) {
                            int d = primes[i];
                            if (d*d >= high) break;
                            int first = Math.max(d*d, (low+d-1)/d*d);
                            if ((first & 1) == 0) first += d;
                            for (int j = (first-low)/2; j < block; j += d) composite[j] = true;
                        }
                    }
                    if (!composite[(p-low)/2]) break;
                    p += 2;
                }
                if (p >= limit) throw new ArithmeticException("prime bound");
            }
            int value = power(p, k);
            if (k < n/10000+2) prefix[k] = value;
            value += prefix[k/10000+1];
            int slot = (k-1)%width;
            if (k > width) {
                int old = window[slot];
                --freq[old];
                if (old < median) --below;
            }
            window[slot] = value;
            ++freq[value];
            if (value < median) ++below;
            if (k < width) continue;

            // Keep the lower middle rank in the current bucket.
            while (below > rank) below -= freq[--median];
            while (below + freq[median] <= rank) below += freq[median++];
            int upper = median;
            if (width%2 == 0 && below + freq[median] == rank+1)
                do { ++upper; } while (freq[upper] == 0);
            total += median + upper;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.1f%n", twiceSum(10000000, 100000)/2.0);
    }
}
