import java.util.*;
class Solver {
    static String solve(int n) {
        int size = (n+1)/2;
        boolean[] prime = new boolean[size];
        Arrays.fill(prime,true);
        prime[0] = false;
        for (int p = 3; p*p <= n; p += 2)
            if (prime[p/2])
                for (int j = p*p/2; j < size; j += p) prime[j] = false;

        int[] freq = new int[size];
        for (int i = 0; i < size; ++i) freq[i] = prime[i] ? 1 : 0;
        int half = 1;
        while (2*half < size) half *= 2;
        long score = 1;  // The final bit of 2 is certain.
        for (; half > 0; half /= 2) {
            for (int i = 0; i < half; ++i) {
                int ones = i+half < size ? freq[i+half] : 0;
                int zeros = freq[i]-(prime[i] ? 1 : 0);  // Exclude already finished primes.
                score += Math.max(zeros, ones);
                freq[i] += ones;
            }
        }
        score += freq[0];  // The first guess is odd.
        return String.format(Locale.ROOT, "%.8f", (double)score/(freq[0]+1));
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
