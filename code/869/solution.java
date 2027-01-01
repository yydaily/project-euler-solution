import java.util.*;
class Solver {
    static String solve(int n) {
        int size = (n+1)/2;
        byte[] prime = new byte[size];
        Arrays.fill(prime, (byte)1);
        int[] wide = null;
        prime[0] = 0;
        for (int p = 3; p*p <= n; p += 2)
            if (prime[p/2] != 0)
                for (int j = p*p/2; j < size; j += p) prime[j] = 0;

        // Store 2*frequency - original prime flag, initially the flag itself.
        int half = 1;
        while (2*half < size) half *= 2;
        long score = 1;  // The final bit of 2 is certain.
        for (int level = 0; half > 0; ++level, half /= 2) {
            if (level == 5) {
                wide = new int[2*half];
                for (int i = 0; i < 2*half; ++i) wide[i] = prime[i];
            }
            for (int i = 0; i < half; ++i) {
                int left = level < 5 ? prime[i] : wide[i];
                int right = i+half >= size ? 0 : (level < 5 ? prime[i+half] : wide[i+half]);
                int ones = (right+1)/2;
                score += Math.max(left/2, ones);
                if (level < 5) prime[i] += 2*ones;
                else wide[i] += 2*ones;
            }
        }
        int odd = (wide == null ? prime[0] : wide[0])/2;
        score += odd;  // The first guess is odd.
        return String.format(Locale.ROOT, "%.8f", (double)score/(odd+1));
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
