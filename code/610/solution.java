class Solver {
    static String roman(int n) {
        String symbols = "IVXLCDM", text = "";
        int place = 100;
        for (int i = 4; i >= 0; i -= 2) {
            int digit = n/place%10;
            char one = symbols.charAt(i), five = symbols.charAt(i+1);
            if (digit == 4 || digit == 9) {
                text += one;
                text += digit == 4 ? five : symbols.charAt(i+2);
            } else {
                if (digit >= 5) text += five;
                for (int j = 0; j < digit%5; ++j) text += one;
            }
            place /= 10;
        }
        return text;
    }

    static double solve() {
        var expect = new java.util.HashMap<String, Double>();
        // Every valid one-letter extension has a larger value.
        for (int n = 999; n >= 0; --n) {
            String s = roman(n);
            double sum = n, weight = 1;
            for (char c : "IVXLCDM".toCharArray()) {
                Double value = expect.get(s+c);
                if (value != null) {
                    sum += 7*value;
                    weight += 7;
                }
            }
            expect.put(s, sum/weight);
        }
        return expect.get("") + 7000.0/43;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve());
    }
}
