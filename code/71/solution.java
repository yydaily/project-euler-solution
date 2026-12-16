class Solver {
    public static void main(String[] args) {
        final int limit = 1_000_000;
        // 3d - 7n = 1 gives (n, d) = (2 + 3k, 5 + 7k).
        int k = (limit - 5) / 7;
        System.out.println(2 + 3 * k);
    }
}
