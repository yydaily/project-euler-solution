import java.math.BigInteger;

class Solver {
    static boolean isCandidate(int firstSum) {
        BigInteger value = BigInteger.valueOf(firstSum);
        // The first addition has already happened. Check sums 1 through 50.
        for (int step = 1; step <= 50; step++) {
            String digits = value.toString();
            String reversed = new StringBuilder(digits).reverse().toString();
            if (digits.equals(reversed)) {
                return false;
            }
            if (step < 50) {
                value = value.add(new BigInteger(reversed));
            }
        }
        return true;
    }

    public static void main(String[] args) {
        final int limit = 10_000;
        // Equal first sums have identical remaining steps. Count every starting number.
        int[] frequency = new int[2 * limit];
        for (int n = 1; n < limit; n++) {
            int reversed = 0;
            for (int x = n; x > 0; x /= 10) {
                reversed = reversed * 10 + x % 10;
            }
            frequency[n + reversed]++;
        }

        int count = 0;
        for (int sum = 1; sum < frequency.length; sum++) {
            if (frequency[sum] > 0 && isCandidate(sum)) {
                count += frequency[sum];
            }
        }
        System.out.println(count);
    }
}
