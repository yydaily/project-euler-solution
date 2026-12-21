class Solver {
    static long solve(int x, int y, int z) {
        // Each direction may be the one with a fixed opposite-face pair.
        long layers = (1L << x) + (1L << y) + (1L << z);
        long pairings = 3 * layers - 12;
        long signs = 1L << (x + y + z - 1);
        return pairings * signs;
    }

    public static void main(String[] args) {
        System.out.println(solve(9, 10, 11));
    }
}
