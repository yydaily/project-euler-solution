class Solver {
    static double solve(int n) {
        double[] prob = new double[2*n];
        prob[0] = 1;
        for (int m = 1; m < 2*n; ++m) {
            for (int k = m-1; k >= 0; --k) {
                double v = (k+1)*prob[k];
                if (k > 0) v += (m-k)*prob[k-1];
                prob[k] = v/m;
            }
        }
        return prob[n-1];
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", solve(80));
    }
}
