import java.util.Locale;

class Solver {
    static double logTwiceSinh(double x) {
        return x + Math.log1p(-Math.exp(-2*x));
    }

    static double logCount(int rows, int cols) {
        int m = Math.min(rows, cols), n = Math.max(rows, cols);
        double sum = 0;
        // Collapse the product over the longer side using a Chebyshev polynomial.
        for (int i = 1; i < m; ++i) {
            double s = Math.sin(Math.PI*i/(2*m));
            double t = 2 * Math.log(s + Math.sqrt(1 + s*s));
            sum += logTwiceSinh(n*t) - logTwiceSinh(t);
        }
        return sum / Math.log(10);
    }

    public static void main(String[] args) {
        double power = logCount(100, 500);
        int exponent = (int) Math.floor(power);
        System.out.printf(Locale.ROOT, "%.4fe%d%n", Math.pow(10, power-exponent), exponent);
    }
}
