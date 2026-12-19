class Solver {
    static long solve(int root) {
        long n = (long)root*root;
        long[] small = new long[root+1], large = new long[root+1];
        for (int i = 1; i <= root; ++i) {
            small[i] = i-1;
            large[i] = n/i-1;
        }
        for (int p = 2; p <= root; ++p) {
            if (small[p] == small[p-1]) continue;
            long before = small[p-1], square = (long)p*p;
            for (int i = 1; i <= root && i <= n/square; ++i) {
                long j = (long)i*p;
                large[i] -= (j <= root ? large[(int)j] : small[(int)(n/j)])-before;
            }
            for (int i = root; i >= square; --i) small[i] -= small[i/p]-before;
        }
        long total = n;
        for (int i = 1; i <= root; ++i) total -= large[i]-small[i-1];
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
