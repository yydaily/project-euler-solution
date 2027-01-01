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
        int first = 0, last = k-1;
        for (int j = 0; j < k-1; ++j) {
            long cut = (j+1)*width;
            if (hi[k-1][j] <= cut) first = j+1;
            else if (lo[k-1][j] >= cut) last = Math.min(last, j);
            if (first > last) return;
        }
        for (int j = 0; j < first; ++j) {
            lo[k][j] = lo[k-1][j];
            hi[k][j] = Math.min(hi[k-1][j], (j+1)*width);
        }
        lo[k][first] = first*width;
        hi[k][first] = (first+1)*width;
        for (int j = first; j < k-1; ++j) {
            lo[k][j+1] = Math.max(lo[k-1][j], (j+1)*width);
            hi[k][j+1] = hi[k-1][j];
        }
        search(k+1);
        // Moving the insertion one slot only changes two intervals.
        for (int pos = first; pos < last; ++pos) {
            long cut = (pos+1)*width;
            lo[k][pos] = lo[k-1][pos];
            hi[k][pos] = cut;
            lo[k][pos+1] = cut;
            hi[k][pos+1] = cut+width;
            search(k+1);
        }
    }

    static double solve() {
        unit = 1;
        for (int k = 1; k <= N; ++k) unit *= k;
        best = N*unit;
        search(1);
        return (double)best/unit;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.12f%n", solve());
    }
}
