class Solver {
    static final int N = 14;

    static double solve() {
        int[] f = new int[N+1]; f[0] = f[1] = 1;
        for (int i = 2; i <= N; i++) f[i] = f[i-1]+f[i-2];
        double[] p = new double[N];
        for (int i = 0; i < N; i++) p[i] = (double)f[i]/f[N];

        // Last column stores expected duration, other columns store win probabilities.
        double[][][] dp = new double[1<<N][N][];
        for (int mask = 1; mask < (1<<N); mask++) {
            int[] a = new int[N];
            int m = 0;
            for (int i = 0; i < N; i++) if ((mask & (1<<i)) != 0) a[m++] = i;
            double[][] rows = dp[mask];
            if (m == 1) {
                rows[a[0]] = new double[N+1];
                rows[a[0]][a[0]] = 1;
                continue;
            }
            double miss = 1;
            double[] first = new double[N+1];
            for (int j = 0; j < m; j++) {
                int i = a[j];
                double[] best = null;
                for (int d = 1; d < m; d++) {
                    int out = a[(j+d)%m], turn = a[(j+(d == 1 ? 2 : 1))%m];
                    double[] v = dp[mask^(1<<out)][turn];
                    if (d == 1 || v[i] > best[i]) best = v;
                }
                rows[i] = new double[N+1];
                for (int k = 0; k <= N; k++) {
                    rows[i][k] = p[i]*best[k]+(k == N ? 1 : 0);
                    first[k] += miss*rows[i][k];
                }
                miss *= 1-p[i];
            }
            // Solve the cyclic equations, then recover the other turns in reverse.
            for (int k = 0; k <= N; k++) rows[a[0]][k] = first[k]/(1-miss);
            for (int j = m-1; j > 0; j--) {
                int i = a[j], next = a[(j+1)%m];
                for (int k = 0; k <= N; k++) rows[i][k] += (1-p[i])*rows[next][k];
            }
        }
        return dp[(1<<N)-1][0][N];
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve());
    }
}
