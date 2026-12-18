import java.util.Locale;

class Solver {
    static double fill(double a, double b, double c, double opposite, int depth) {
        // The two curvatures tangent to a, b and c sum to 2*(a+b+c).
        double k = 2 * (a + b + c) - opposite;
        double area = 1 / (k * k);
        if (depth == 1) return area;
        double first = fill(a, b, k, c, depth - 1);
        if (a == b && b == c) return area + 3 * first;
        double second = fill(a, c, k, b, depth - 1);
        if (a == b) return area + first + 2 * second;
        return area + first + second + fill(b, c, k, a, depth - 1);
    }

    public static void main(String[] args) {
        double outer = 3 - 2 * Math.sqrt(3);
        double centre = fill(1, 1, 1, outer, 10);
        double edge = fill(1, 1, outer, 1, 10);
        double uncovered = 1 - (3 + centre + 3 * edge) * outer * outer;
        System.out.printf(Locale.ROOT, "%.8f%n", uncovered);
    }
}
