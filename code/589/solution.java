class Solver {
    static double expected(int m, int n) {
        int low = n+5, high = m+5, width = high-low+1, rhs = high+1;
        double[][] a = new double[rhs][rhs+1];
        for (int d = 0; d <= high; ++d) {
            a[d][d] = width*width;
            a[d][rhs] = width*width*(low+high)/2.0;
            for (int z = -high; z <= high-d-low; ++z) {
                int left = Math.max(low, Math.max(low-d, 0)-z);
                int right = Math.min(high, high-d-z);
                int ways = Math.max(0, right-left+1);
                a[d][Math.abs(z)] -= ways;
                if (z > 0) a[d][rhs] -= z*ways;
            }
        }
        // Eliminate every variable except the zero gap.
        for (int k = high; k > 0; --k) {
            for (int i = 0; i < k; ++i) {
                if (a[i][k] == 0) continue;
                double factor = a[i][k]/a[k][k];
                for (int j = 0; j < k; ++j)
                    a[i][j] -= factor*a[k][j];
                a[i][rhs] -= factor*a[k][rhs];
            }
        }
        return a[0][rhs]/a[0][0] - 5;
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
