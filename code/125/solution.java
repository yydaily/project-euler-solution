import java.util.HashSet;
import java.util.Set;

class Solver {
    static boolean isPalindrome(int value) {
        int reversed = 0;
        for (int n = value; n > 0; n /= 10)
            reversed = reversed * 10 + n % 10;
        return reversed == value;
    }

    public static void main(String[] args) {
        final int limit = 100_000_000;
        Set<Integer> palindromes = new HashSet<>();
        for (int i = 1; i * i + (i + 1) * (i + 1) < limit; i++) {
            int sum = i * i;
            for (int j = i + 1; ; j++) {
                sum += j * j;
                if (sum >= limit)
                    break;
                // Every eight-digit palindrome is divisible by 11.
                if (sum >= 10_000_000 && sum < 100_000_000 && sum % 11 != 0)
                    continue;
                if (isPalindrome(sum))
                    palindromes.add(sum);
            }
        }
        long total = 0;
        for (int value : palindromes)
            total += value;
        System.out.println(total);
    }
}
