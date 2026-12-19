import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        double n = 1e10, m = 4000;
        double delta = (2 - 1 / n) / n;
        // Integrate the first three terms of (x^2 - delta)^m.
        double integral = 1 / (2 * m + 1) - m * delta / (2 * m - 1)
                        + m * (m - 1) * delta * delta / (2 * (2 * m - 3));
        double expected = n / 2 + n / 2 * integral;
        System.out.printf(Locale.ROOT, "%.2f%n", expected);
    }
}
