class Solver {
    static double solve(int k, int m) {
        int[][] counts = new int[k][5];
        int r = 306;
        for (int i = 0; i < k; ++i)
            for (int j = 0; j < m; ++j) {
                ++counts[i][r%5];
                r = r*r%10007;
            }
        double[] a = new double[k], b = new double[k];
        while (true) {
            double error = 0;
            for (int i = 0; i < k; ++i) {
                int[] c = counts[i];
                double x = a[i], y = a[(i*i+1)%k];
                b[i] = (c[0]+c[1]*x*x+c[2]*a[2*i%k]+c[3]*y*y*y+c[4]*x*a[(i+1)%k])/m;
                error = Math.max(error, Math.abs(b[i]-a[i]));
            }
            if (error < 1e-14) return b[0];
            double[] tmp = a; a = b; b = tmp;
        }
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(500, 10));
    }
}
