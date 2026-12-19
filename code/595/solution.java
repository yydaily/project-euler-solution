class Solver {
    static double solve(int limit) {
        double[] stay = new double[limit+1], expected = new double[limit+1];
        stay[1] = 1;
        for (int n = 2; n <= limit; ++n) {
            double leave = 0, future = 0, weight = 1;
            for (int j = n-1; j >= 1; --j) {
                weight /= n-j;
                double prob = j*stay[j]*weight/n;
                leave += prob;
                future += prob*expected[j];
            }
            stay[n] = 1-leave;
            // weight/n is the probability of starting fully sorted.
            expected[n] = (1 - weight/n + future)/leave;
        }
        return expected[limit];
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(52));
    }
}
