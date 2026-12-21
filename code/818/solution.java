class Solver {
    static long[] line(int a, int b, int c) {
        long[] bits = new long[2];
        for (int v : new int[]{a,b,c}) bits[v/64] |= 1L << (v%64);
        return bits;
    }

    static int third(int a, int b) {
        int c = 0;
        for (int s = 1; s <= 27; s *= 3) c += (3-(a/s+b/s)%3)%3*s;
        return c;
    }

    static long choose(int n, int k) {
        long result = 1;
        for (int i = 1; i <= k; ++i) result = result*(n-i+1)/i;
        return result;
    }

    static long solve(int n) {
        long[][] lines = new long[1080][];
        int count = 0;
        for (int a = 0; a < 81; ++a) {
            for (int b = a+1; b < 81; ++b) {
                int c = third(a,b);
                if (c > b) lines[count++] = line(a,b,c);
            }
        }

        // Equal, intersecting, parallel, skew.
        long[][] second = {line(0,1,2), line(0,3,6), line(3,4,5), line(9,12,15)};
        int weights[] = {1, 117, 26, 936};
        long[] freq = new long[13];
        for (int t = 0; t < 4; ++t) {
            long lo = second[0][0] | second[t][0];
            long hi = second[0][1] | second[t][1];
            for (long[] next : lines) {
                long x = lo | next[0], y = hi | next[1];
                for (long[] last : lines) {
                    int k = Long.bitCount(x | last[0]) + Long.bitCount(y | last[1]);
                    freq[k] += weights[t];
                }
            }
        }
        long ans = 0;
        for (int k = 3; k <= 12 && k <= n; ++k) ans += freq[k]*choose(81-k,n-k);
        return ans*1080;
    }

    public static void main(String[] args) {
        System.out.println(solve(12));
    }
}
