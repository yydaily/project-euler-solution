class Solver {
    static long solve(long n) {
        long total = 0;
        for (long power = 2; power <= n+1; power *= 2) {
            // Count rows where the low bits permit a borrow at this power.
            total += n+2-power-(n+1)/power;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
