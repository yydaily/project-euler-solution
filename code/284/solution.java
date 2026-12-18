class Solver {
    static String solve(int length) {
        int[] digits = new int[length];
        digits[0] = 7;
        int carry = 49 / 14;
        int left = 7, right = 8, total = 1 + left + right;
        for (int i = 1; i < length; ++i) {
            // The two terms containing the unknown digit sum to 14 * digit.
            int sum = carry;
            for (int j = 1; j < i; ++j)
                sum += digits[j] * digits[i - j];
            int digit = sum % 14, other = 13 - digit;
            digits[i] = digit;
            carry = sum / 14 + digit;
            left += digit;
            right += other;
            if (digit != 0)
                total += left;
            if (other != 0)
                total += right;
        }
        String result = "";
        while (total > 0) {
            result = "0123456789abcd".charAt(total % 14) + result;
            total /= 14;
        }
        return result;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
