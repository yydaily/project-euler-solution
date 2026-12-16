class Solver {
    public static void main(String[] args) {
        // H(h) = T(2h - 1). For P(p) = H(h), x = 6p - 1 and y = 4h - 1
        // satisfy x^2 - 3y^2 = -2. Start at the given match, 40755.
        long x = 6 * 165 - 1;
        long y = 4 * 143 - 1;
        do {
            // Multiplication by 2 + sqrt(3) generates consecutive solutions.
            long nextX = 2 * x + 3 * y;
            y = x + 2 * y;
            x = nextX;
        } while (x % 6 != 5 || y % 4 != 3);

        long h = (y + 1) / 4;
        System.out.println(h * (2 * h - 1));
    }
}
