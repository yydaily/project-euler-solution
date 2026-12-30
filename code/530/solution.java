class Solver {
    static long pairs(long x) {
        int root = (int)Math.sqrt(x);
        long total = 0;
        for (int i = 1; i <= root; ++i) total += x/i;
        return 2*total-(long)root*root;
    }

    static long solve(long n) {
        int root = (int)Math.sqrt(n);
        int bound = Math.min(root, (int)(4*Math.cbrt(n)+0.5));
        long[] small = new long[bound+1];
        for (int i = 1; i <= bound; ++i) small[i] = i;
        for (int p = 2; p <= bound; ++p) {
            if (small[p] != p) continue;
            for (int j = p; j <= bound; j += p) small[j] -= small[j]/p;
        }
        for (int i = 1; i <= bound; ++i) small[i] += small[i-1];

        // large[x] is the totient prefix sum at floor(sqrt(n/x)).
        int limit = (int)(n/((long)(bound+1)*(bound+1)));
        long[] large = new long[limit+1];
        for (int x = limit; x >= 1; --x) {
            int y = (int)Math.sqrt(n/x);
            long value = (long)y*(y+1)/2;
            for (int i = 2; i <= y; ) {
                int q = y/i, end = y/q;
                long prefix = q <= bound ? small[q] : large[x*i*i];
                value -= (end-i+1)*prefix;
                i = end+1;
            }
            large[x] = value;
        }

        long total = 0, previous = 0;
        for (long d = 1; d <= root; ) {
            long x = n/(d*d);
            int right = (int)Math.sqrt(n/x);
            long current = right <= bound ? small[right] : large[(int)x];
            total += (current-previous)*pairs(x);
            previous = current;
            d = right+1;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000L));
    }
}
