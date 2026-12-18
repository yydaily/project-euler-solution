class Solver {
    public static void main(String[] args) {
        long r = 1_000_000_000L;
        long h = r / 8;
        long limit = 2 * h * h - 1;
        // The largest allowed y decreases as x increases.
        long y = 2 * h;
        while (y * y > limit) y--;
        long disk = 1 + 4 * y + 4 * (h - 1);  // Center, axes and diagonals.
        for (long x = 1; x < h; x++) {
            while (x * x + y * y > limit) y--;
            disk += 8 * (y - x);
        }

        long atO = r * r;
        long atC = r * r / 2;
        long atB = disk - (2 * h - 1);  // Exclude the open segment OC.
        System.out.println(atO + atC + atB);
    }
}
