class Solver {
    static int digitSum(int value) {
        int sum = 0;
        while (value > 0) {
            sum += value % 10;
            value /= 10;
        }
        return sum;
    }

    static long count(int length) {
        final int offset = 9 * length;
        long[][] dp = new long[137][2 * offset + 1];
        dp[0][offset] = 1;
        for (int i = 0; i < length; ++i) {
            long[][] next = new long[137][2 * offset + 1];
            for (int carry = 0; carry < 137; ++carry) {
                for (int d = 0; d < 10; ++d) {
                    int value = 137 * d + carry;
                    int delta = d - value % 10;
                    for (int j = offset - 9 * i; j <= offset + 9 * i; ++j)
                        next[value / 10][j + delta] += dp[carry][j];
                }
            }
            dp = next;
        }
        long total = 0;
        for (int carry = 0; carry < 137; ++carry) {
            int sum = digitSum(carry);
            if (sum <= offset) total += dp[carry][offset + sum];
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(count(18));
    }
}
