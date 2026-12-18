import java.util.Locale;

class Solver {
    static double radius(double x) {
        return Math.sqrt(x * (0.5 - x));
    }

    // Integral of the circle's vertical half-height from 1/4 to x.
    static double arc(double x) {
        return (x - 0.25) * radius(x) / 2 + Math.asin(4 * x - 1) / 32;
    }

    static double area(double a, double b, double left, double right) {
        double width = b - a;
        double low = Math.min(radius(a), radius(b));
        double high = Math.max(radius(a), radius(b));
        double bottom = Math.min(left, right);
        double top = Math.max(left, right) + width;
        if (top <= 0.5 - high) return 0;
        if (bottom >= 0.5 + high) return 2 * (arc(b) - arc(a));
        if (bottom >= 0.5 - low && top <= 0.5 + low) {
            // The curve is a chord plus a scaled copy of the entire curve.
            return width * (left + right + width - 1) / 2 + arc(b) - arc(a);
        }
        if (width <= 0x1p-36) return 0;
        double mid = (a + b) / 2;
        double height = (left + right + width) / 2;
        return area(a, mid, left, height) + area(mid, b, height, right);
    }

    public static void main(String[] args) {
        double result = area(0, 0.25, 0, 0.5) + area(0.25, 0.5, 0.5, 0.5);
        System.out.printf(Locale.ROOT, "%.8f%n", result);
    }
}
