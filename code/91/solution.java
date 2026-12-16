class Solver {
    private static int gcd(int a, int b) {
        while (b != 0) {
            int remainder = a % b;
            a = b;
            b = remainder;
        }
        return a;
    }

    public static void main(String[] args) {
        final int n = 50;
        int total = 3 * n * n; // Right angle at the origin or on one of the axes.
        for (int x = 1; x <= n; x++) {
            for (int y = 1; y <= n; y++) {
                int g = gcd(x, y);
                int dx = y / g, dy = x / g;
                // Count steps to the upper left. Reflection covers the lower right.
                total += 2 * Math.min(x / dx, (n - y) / dy);
            }
        }
        System.out.println(total);
    }
}
