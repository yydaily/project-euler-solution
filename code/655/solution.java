class Solver {
    static final int modulus = 10000019;

    static long divisible(int length) {
        int[] ten = new int[length];
        ten[0] = 1;
        for (int i = 1; i < length; i++) {
            ten[i] = ten[i - 1] * 10 % modulus;
        }
        long[] ways = new long[modulus];
        long[] next = new long[modulus];
        ways[0] = 1;
        for (int i = 0; i < (length + 1) / 2; i++) {
            int j = length - 1 - i;
            int weight = ten[i];
            if (i != j) {
                weight = (weight + ten[j]) % modulus;
            }
            // 沿余数环移动一个权重，长度为 10 的窗口对应数字 0 至 9。
            int add = 0;
            int remove = (modulus - (10 * weight) % modulus) % modulus;
            long window = 0L;
            for (int digit = 1; digit < 11; digit++) {
                window += ways[(modulus - (digit * weight) % modulus) % modulus];
            }
            for (int k = 0; k < modulus; k++) {
                window += ways[add] - ways[remove];
                next[add] = window;
                add += weight;
                remove += weight;
                if (add >= modulus) {
                    add -= modulus;
                }
                if (remove >= modulus) {
                    remove -= modulus;
                }
            }
            long[] temporary = ways;
            ways = next;
            next = temporary;
        }
        return ways[0];
    }

    public static void main(String[] args) {
        // 不足位数的同奇偶回文可以在两端补零，除去两次计入的全零串。
        System.out.println(divisible(31) + divisible(32) - 2);
    }
}
