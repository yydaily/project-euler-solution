class Solver {
    static double tail(int n, int m, int shift) {
        if (n - shift < m) return 0;
        double ratio = 1;
        for (int i = 1; i < m; ++i)
            ratio *= (double)(n - i - shift) / (n - i);
        return ratio;
    }

    static double expected(int n, int m) {
        double sum = 0, error = 0;
        for (int t = 0; t <= (n - m) / (m - 1); ++t) {
            double a = tail(n, m, (m - 1) * t);
            double b = tail(n, m, m * t);
            double term = (a + (m - 1) * (a - b)) - error;
            double next = sum + term;
            error = (next - sum) - term;
            sum = next;
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.5f%n", expected(10000000, 100));
    }
}
