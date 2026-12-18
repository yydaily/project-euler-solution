class Solver {
    static double area(double r) {
        return r * r * (Math.PI / 4 - Math.asin(1 / r)) - Math.sqrt(r * r - 1) + 1;
    }

    static double expected(int n) {
        // Combine the two weights for each intermediate radius first.
        double sum = area(n + 0.5) / n, correction = 0;
        for (int k = 1; k < n; ++k) {
            double term = area(k + 0.5) / ((double) k * (k + 1)) - correction;
            double next = sum + term;
            correction = (next - sum) - term;
            sum = next;
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.5f%n", expected(100000));
    }
}
