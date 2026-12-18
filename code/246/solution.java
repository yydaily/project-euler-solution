class Solver {
    static final long A = 7500L * 7500, B = A - 5000L * 5000;

    static boolean insideOuter(long x, long y) {
        // Fill in the ellipse so the outer boundary is monotone.
        long trace = x * x + y * y - A - B;
        long det = B * x * x + A * y * y - A * B;
        return trace <= 0 || trace * trace < 4 * det;
    }

    public static void main(String[] args) {
        long outer = 3 * 7500, inner = 7500, total = 0;
        for (long x = 0; ; ++x) {
            while (outer >= 0 && !insideOuter(x, outer)) --outer;
            if (outer < 0) break;
            while (inner >= 0 && B * x * x + A * inner * inner > A * B) --inner;
            long height = 2 * outer + 1 - Math.max(0, 2 * inner + 1);
            total += x == 0 ? height : 2 * height;
        }
        System.out.println(total);
    }
}
