class Solver {
    static final long MOD = 14_348_907;  // 3^15

    public static void main(String[] args) {
        long[] count = {1}, total = {0};
        long answer = 45, place = 1;
        for (int width = 1; width <= 23; width++) {
            long[] newCount = new long[count.length + 9];
            long[] newTotal = new long[newCount.length];
            for (int s = 0; s < count.length; s++) {
                for (int digit = 0; digit <= 9; digit++) {
                    int i = s + digit;
                    newCount[i] = (newCount[i] + count[s]) % MOD;
                    newTotal[i] = (newTotal[i] + 10 * total[s] + digit * count[s]) % MOD;
                }
            }

            place = place * 10 % MOD;
            for (int s = 0; s < newCount.length; s++) {
                // Remove strings starting with zero only from the left half.
                long lc = newCount[s], ls = newTotal[s];
                if (s < count.length) {
                    lc = (lc - count[s] + MOD) % MOD;
                    ls = (ls - total[s] + MOD) % MOD;
                }
                long left = ls * newCount[s] % MOD * place % MOD;
                long right = lc * newTotal[s] % MOD;
                long even = left + right;
                long odd = 100 * left + 10 * right + 45 * (lc * newCount[s] % MOD) * place;
                answer = (answer + even + odd) % MOD;
            }
            count = newCount;
            total = newTotal;
        }
        System.out.println(answer);
    }
}
