class Solver {
    static double solve(int a, int b) {
        if (a == b) return 0;
        int s = a+b;
        double term = 1, visits = 1;
        for (int k = 0; k < 240; ++k) {
            for (int i = 1; i <= a; ++i)
                term *= (s*k+i) / (2.0*(a*k+i));
            for (int i = 1; i <= b; ++i)
                term *= (s*k+a+i) / (2.0*(b*k+i));
            visits += term;
        }
        return 1 / visits;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.9f%n", solve(89, 97));
    }
}
