class Solver {
    static long solve(int digits) {
        long power = 1, wins = 0;
        for (int length = 1; length <= digits; ++length) {
            long losing = power - wins;  // Includes zero.
            wins += 9 * (length % 2 == 1 ? power : losing);
            power *= 10;
        }
        return wins;
    }

    public static void main(String[] args) {
        System.out.println(solve(18));
    }
}
