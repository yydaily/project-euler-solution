class Solver {
    public static void main(String[] args) {
        double x = 1.4, y = -9.6;
        double dx = x, dy = y - 10.1;
        int hits = 0;
        while (y <= 0 || Math.abs(x) > 0.01) {
            hits++;
            // Reflect the incoming direction across the tangent.
            double nx = 4 * x, ny = y;
            double scale = 2 * (dx * nx + dy * ny) / (nx * nx + ny * ny);
            dx -= scale * nx;
            dy -= scale * ny;

            // The current point is the root t = 0. Take the other root.
            double t = -2 * (nx * dx + ny * dy) / (4 * dx * dx + dy * dy);
            x += t * dx;
            y += t * dy;
        }
        System.out.println(hits);
    }
}
