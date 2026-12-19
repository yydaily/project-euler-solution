import java.util.Locale;

class Solver {
    // Volume of a unit-thick coating for a >= b > 0.
    static double chocolate(double a, double b) {
        if (a == b) return 4 * Math.PI * (a * a + a + 1.0 / 3);
        double c = Math.sqrt(a * a - b * b);
        double area = a * a + a * b * b / c * Math.log((a + c) / b);
        double curvature = b + a * a / c * Math.atan(c / b);
        return 2 * Math.PI * (area + curvature + 2.0 / 3);
    }

    public static void main(String[] args) {
        System.out.printf(Locale.ROOT, "%.8f%n", chocolate(3, 1));
    }
}
