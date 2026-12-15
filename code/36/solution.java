class Solver {
    private static boolean isBinaryPalindrome(int n) {
        // The leading bit is 1, so the last bit must also be 1.
        if (n % 2 == 0) {
            return false;
        }

        int reversed = 0;
        for (int bits = n; bits > 0; bits >>= 1) {
            reversed = (reversed << 1) | (bits & 1);
        }
        return reversed == n;
    }

    public static void main(String[] args) {
        int total = 0;
        // Up to six digits need at most three digits in the left half.
        for (int prefix = 1; prefix < 1000; prefix++) {
            // Skip the middle digit for odd lengths, e.g. 58 gives 585 and 5885.
            for (int suffix : new int[] {prefix / 10, prefix}) {
                int n = prefix;
                for (; suffix > 0; suffix /= 10) {
                    n = n * 10 + suffix % 10;
                }
                if (isBinaryPalindrome(n)) {
                    total += n;
                }
            }
        }
        System.out.println(total);
    }
}
