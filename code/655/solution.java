class Solver {
    static final int modulus = 10000019;

    static void enumerateDigits(int[] weights, int i, int end, int r, int[] count) {
        if (i == end) {
            ++count[r];
            return;
        }
        for (int d = 0; d < 10; ++d) {
            enumerateDigits(weights, i+1, end, r, count);
            r += weights[i];
            if (r >= modulus) r -= modulus;
        }
    }

    static int[] histogram(int[] weights, int begin, int end) {
        int split = Math.min(begin+7, end);
        int[] count = new int[modulus];
        enumerateDigits(weights, begin, split, 0, count);
        for (int i = split; i < end; ++i) {
            int[] next = count.clone();
            int shift = 0;
            for (int d = 1; d < 10; ++d) {
                shift = (shift + weights[i]) % modulus;
                // Split the cyclic shift into two sequential reads.
                for (int r = 0; r < shift; ++r) next[r] += count[r+modulus-shift];
                for (int r = shift; r < modulus; ++r) next[r] += count[r-shift];
            }
            count = next;
        }
        return count;
    }

    static long divisible(int length) {
        int[] ten = new int[length];
        ten[0] = 1;
        for (int i = 1; i < length; ++i) ten[i] = ten[i-1]*10 % modulus;
        int half = (length+1)/2, mid = half/2;
        int[] weights = new int[half];
        for (int i = 0; i < half; ++i) {
            int j = length-1-i;
            int w = i == j ? ten[i] : (ten[i]+ten[j]) % modulus;
            weights[i] = i < mid ? w : (modulus-w) % modulus;
        }
        int[] left = histogram(weights, 0, mid);
        int[] right = histogram(weights, mid, half);
        long total = 0;
        for (int r = 0; r < modulus; ++r) total += (long)left[r]*right[r];
        return total;
    }

    public static void main(String[] args) {
        // 不足位数的同奇偶回文可以在两端补零，除去两次计入的全零串。
        System.out.println(divisible(31) + divisible(32) - 2);
    }
}
