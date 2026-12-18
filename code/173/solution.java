class Solver {
    public static void main(String[] args) {
        // For thickness a and hole side h, the tile count is 4*a*(a+h).
        final int bound = 1_000_000 / 4;
        int total = 0;
        for (int a = 1; a * (a + 1) <= bound; ++a) {
            total += bound / a - a;
        }
        System.out.println(total);
    }
}
