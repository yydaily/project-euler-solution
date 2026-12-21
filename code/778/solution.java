class Solver {
    static final long MOD = 1000000009;


    static long[] combine(long[] a, long[] b) {
        long[] c = new long[10];
        for (int i = 0; i < 10; ++i)
            for (int j = 0; j < 10; ++j) {
                int k = i*j%10;
                c[k] = (c[k] + a[i]*b[j]) % MOD;
            }
        return c;
    }

    static long solve(int r, long m) {
        long total = 0;
        for (long place = 1; place <= m; place *= 10) {
            long full = (m+1)/(10*place), rest = (m+1)%(10*place);
            long[] freq = new long[10], dist = new long[10];
            for (int d = 0; d < 10; ++d) {
                long extra = rest - d*place;
                freq[d] = full*place + (extra < 0 ? 0 : Math.min(extra, place));
            }
            dist[1] = 1;
            for (int e = r; e > 0; e /= 2) {
                if (e%2 == 1) dist = combine(dist, freq);
                freq = combine(freq, freq);
            }
            for (int d = 1; d < 10; ++d)
                total = (total + place*d*dist[d]) % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(234567,765432));
    }
}
