class Solver {
    static double solve(int k) {
        int n = k*(k-1)/2 + 1;
        double probability = 1;
        for (int i = 2; i <= k; ++i) {
            if (i > 2) probability *= n;
            for (int j = 0; j < i; ++j)
                probability /= n-j;
        }
        return probability;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.10e%n", solve(7));
    }
}
