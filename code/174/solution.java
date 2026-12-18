class Solver {
    public static void main(String[] args) {
        final int bound = 1_000_000 / 4;
        byte[] ways = new byte[bound + 1];
        for (int a = 1; a * (a + 1) <= bound; ++a) {
            // Each pair a < b gives one frame with 4*a*b tiles.
            for (int product = a * (a + 1); product <= bound; product += a) {
                if (ways[product] < 11) ++ways[product];
            }
        }
        int total = 0;
        for (byte count : ways) {
            if (1 <= count && count <= 10) ++total;
        }
        System.out.println(total);
    }
}
