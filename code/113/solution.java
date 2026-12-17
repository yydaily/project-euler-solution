class Solver {
    static long choose(int n, int k) {
        long result = 1;
        for (int i = 1; i <= k; i++)
            result = result * (n - i + 1) / i;
        return result;
    }

    public static void main(String[] args) {
        final int digits = 100;
        long increasing = choose(digits + 9, 9) - 1;
        long decreasing = choose(digits + 10, 10) - 1 - digits;
        // Nine constant-digit numbers of each length belong to both groups.
        System.out.println(increasing + decreasing - 9L * digits);
    }
}
