class Solver {
    public static void main(String[] args) {
        final int maxDigits = 9;
        int total = 0;
        // Even lengths: 20 outer pairs, then 30 choices per inner pair.
        int ways = 20;
        for (int length = 2; length <= maxDigits; length += 2) {
            total += ways;
            ways *= 30;
        }
        // Lengths 4k+3: 5 center digits and alternating carries.
        ways = 20 * 5;
        for (int length = 3; length <= maxDigits; length += 4) {
            total += ways;
            ways *= 20 * 25;
        }
        System.out.println(total);
    }
}
