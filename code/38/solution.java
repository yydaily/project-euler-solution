class Solver {
    private static boolean hasDistinctNonzeroDigits(int n) {
        boolean[] seen = new boolean[10];
        while (n > 0) {
            int digit = n % 10;
            if (digit == 0 || seen[digit]) {
                return false;
            }
            seen[digit] = true;
            n /= 10;
        }
        return true;
    }

    public static void main(String[] args) {
        // To beat 918273645, x must start with 9. Five digits already make x and 2x too long.
        // Two- and three-digit values skip length 9 (8 -> 11 and 7 -> 11).
        // For four digits, 2x must start with 18 since 19 repeats 9, so x < 9500.
        // 90xx contains zero and 91xx repeats the 1 in 2x.
        for (int x = 9499; x >= 9200; x--) {
            int candidate = x * 100000 + 2 * x;
            if (hasDistinctNonzeroDigits(candidate)) {
                System.out.println(candidate);
                break;
            }
        }
    }
}
