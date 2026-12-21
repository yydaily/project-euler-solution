class Solver {
    static final int N = 17;
    static long[][] lo = new long[N+1][N], hi = new long[N+1][N];
    static long unit = 1, best;

    static void search(int k) {
        if (k > N) {
            long sum = 0;
            for (int i = 0; i < N; ++i) sum += lo[N][i];
            best = Math.min(best, sum);
            return;
        }
        long width = unit/k;
        for (int pos = 0; pos < k; ++pos) {
            int i = 0;
            for (; i < k; ++i) {
                int j = i < pos ? i : i-1;
                long left = i == pos ? 0 : lo[k-1][j];
                long right = i == pos ? unit : hi[k-1][j];
                lo[k][i] = Math.max(left, i*width);
                hi[k][i] = Math.min(right, (i+1)*width);
                if (lo[k][i] >= hi[k][i]) break;
            }
            if (i == k) search(k+1);
        }
    }

    static double solve() {
        for (int k = 1; k <= N; ++k) unit *= k;
        best = N*unit;
        search(1);
        return (double)best/unit;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.12f%n", solve());
    }
}
