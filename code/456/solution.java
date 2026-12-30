class Solver {
    public static void main(String[] args) {
        int n = 2000000, size = 0;
        int[] keys = new int[n];
        long x = 1, y = 1, positive = 0;
        for (int i = 0; i < n; i++) {
            x = x * 1248 % 32323;
            y = y * 8421 % 30103;
            long a = x - 16161, b = y - 15051;
            if (a == 0 && b == 0) continue;
            int sign = a > 0 || (a == 0 && b > 0) ? 1 : 0;
            // Normalize to [-1, 1] so the direction and sign fit in 32 bits.
            long dy = sign == 1 ? b : -b;
            int slope = (int) (dy * 1000000000 / (Math.abs(a) + Math.abs(b)));
            keys[size++] = 2 * slope + sign;
            positive += sign;
        }
        java.util.Arrays.sort(keys, 0, size);

        long negative = size - positive, leftPos = 0, leftNeg = 0, total = 0;
        int i = 0;
        while (i < size) {
            int start = i;
            long slope = (keys[i] & ~1), pos = 0;
            while (i < size && (keys[i] & ~1) == slope) pos += keys[i++] & 1;
            long neg = i - start - pos;
            positive -= pos;
            negative -= neg;
            // Count alternating signs on three different lines.
            total += neg * leftPos * positive + pos * leftNeg * negative;
            leftPos += pos;
            leftNeg += neg;
        }
        System.out.println(total);
    }
}
