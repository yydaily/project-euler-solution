import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        int n = 1024;
        double v = 2 - Math.sqrt((22 - 5 * Math.PI) / 3);
        // Both endpoints have speed 3v. Simpson weights alternate between 4 and 2.
        double sum = 6 * v;
        for (int i = 1; i < n; ++i) {
            double t = (double) i / n, u = 1 - t;
            double a = 2 * (1 - v) * t * u;
            sum += (i % 2 == 1 ? 4 : 2) * 3 * Math.hypot(a + v*t*t, a + v*u*u);
        }
        double length = sum / (3 * n);
        System.out.printf(Locale.ROOT, "%.10f%n", 100 * (length - Math.PI/2) / (Math.PI/2));
    }
}
