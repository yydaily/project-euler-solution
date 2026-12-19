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
        boolean[] composite = new boolean[limit/2];
        for (int p = 3; p*p < limit; p += 2)
            if (!composite[p/2])
                for (int j = p*p/2; j < limit/2; j += p) composite[j] = true;

        int[] prefix = new int[n/10000+2], window = new int[width], freq = new int[20013];
        int rank = (width-1)/2, median = 0, below = 0, p = 2;
        long total = 0;
        for (int k = 1; k <= n; ++k) {
            if (k > 1) {
                p = k == 2 ? 3 : p+2;
                while (p < limit && composite[p/2]) p += 2;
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
