class Solver {
    public static void main(String[] args) {
        // Multiply (2*total - 1) + (2*blue - 1)*sqrt(2) by 3 + 2*sqrt(2).
        long blue = 3, total = 4;
        while (total <= 1_000_000_000_000L) {
            long nextBlue = 3 * blue + 2 * total - 2;
            total = 4 * blue + 3 * total - 3;
            blue = nextBlue;
        }
        System.out.println(blue);
    }
}
