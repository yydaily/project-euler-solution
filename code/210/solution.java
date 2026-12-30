class Solver {
    public static void main(String[] args) {
        long r = 1_000_000_000L;
        long h = r / 8;
        long limit = 2 * h * h - 1;
        // Scan from the diagonal to the axis. The upper bound rises by at most one.
        long y = h, octant = 0;
        for (long x = h - 1; x >= 0; --x) {
            if (x * x + (y + 1) * (y + 1) <= limit) ++y;
            if (x > 0) octant += y - x;
        }
        long disk = 8 * octant + 4 * y + 4 * (h - 1) + 1;

        long atO = r * r;
        long atC = r * r / 2;
        long atB = disk - (2 * h - 1);  // Exclude the open segment OC.
        System.out.println(atO + atC + atB);
    }
}
