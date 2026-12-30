class Solver {
    static double expected(int m, int n) {
        int low = n+5, high = m+5, width = high-low+1;
        // After halving row zero, a[d][r] stores the symmetric entry (d, d-r).
        double[][] a = new double[high+1][width];
        double[] rhs = new double[high+1];
        for (int d = 0; d <= high; ++d) {
            int t = Math.max(0, width-d);
            rhs[d] = width*width*(low+high)/2.0 - t*(t*t-1)/6.0;
            for (int r = 0; r <= d && r < width; ++r) {
                int j = d-r;
                int ways = width-d+Math.min(j, low);
                if (j > 0) ways += Math.max(0, t-j);
                a[d][r] = -ways;
            }
            a[d][0] += width*width;
        }
        a[0][0] *= 0.5;
        rhs[0] *= 0.5;

        // Eliminate only the lower triangle inside the band.
        for (int k = high; k > 0; --k) {
            int size = Math.min(k+1, width);
            for (int r = 1; r < size; ++r) {
                int i = k-r;
                double factor = a[k][r]/a[k][0];
                for (int j = 0; j < size-r; ++j)
                    a[i][j] -= factor*a[k][r+j];
                rhs[i] -= factor*rhs[k];
            }
        }
        return rhs[0]/a[0][0] - 5;
    }

    static double solve(int limit) {
        double total = 0;
        for (int m = 2; m <= limit; ++m)
            for (int n = 1; n < m; ++n)
                total += expected(m, n);
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.2f%n", solve(100));
    }
}
