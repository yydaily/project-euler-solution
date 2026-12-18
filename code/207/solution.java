class Solver {
    public static void main(String[] args) {
        // Exactly p perfect partitions for 2^p - 1 <= count <= 2^(p+1) - 2.
        for (int p = 1; ; p++) {
            long count = Math.max((1L << p) - 1, 12345L * p + 1);
            if (count <= (1L << (p + 1)) - 2) {
                System.out.println(count * (count + 1));
                return;
            }
        }
    }
}
