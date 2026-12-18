import java.util.Locale;

class Solver {
    static double expectation(int players) {
        int half = players / 2;
        // The bounded root of r^2 + 10r + 1 = 0 gives the boundary correction.
        double power = Math.pow(-1 / (5 + Math.sqrt(24)), half);
        double correction = 3 * players / Math.sqrt(96) * (1 - power) / (1 + power);
        return 1.5 * half * half + correction;
    }

    public static void main(String[] args) {
        System.out.printf(Locale.ROOT, "%.6f%n", expectation(100));
    }
}
