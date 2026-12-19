import java.util.ArrayList;

class Solver {
    static final int MASK = (1 << 30) - 1;

    static String say(String s) {
        var out = new StringBuilder();
        for (int i = 0; i < s.length();) {
            int j = i + 1;
            while (j < s.length() && s.charAt(j) == s.charAt(i)) ++j;
            out.append(j - i).append(s.charAt(i));
            i = j;
        }
        return out.toString();
    }

    static boolean candidate(char last, String right) {
        for (int i = 0; i < 15; ++i) {
            if (last == right.charAt(0)) return false;
            right = say(right);
        }
        return true;
    }

    static int[][] multiply(int[][] a, int[][] b) {
        int n = b.length;
        int[][] out = new int[a.length][n];
        for (int i = 0; i < a.length; ++i)
            for (int k = 0; k < n; ++k)
                for (int j = 0; j < n; ++j)
                    out[i][j] = (out[i][j] + a[i][k] * b[k][j]) & MASK;
        return out;
    }

    public static void main(String[] args) {
        var parts = new ArrayList<String>();
        var moves = new ArrayList<ArrayList<Integer>>();
        parts.add("1");
        for (int i = 0; i < parts.size(); ++i) {
            String s = say(parts.get(i));
            var row = new ArrayList<Integer>();
            int start = 0;
            for (int j = 1; j <= s.length(); ++j) {
                if (j < s.length() && !candidate(s.charAt(j - 1), s.substring(j))) continue;
                String part = s.substring(start, j);
                if (!parts.contains(part)) parts.add(part);
                row.add(parts.indexOf(part));
                start = j;
            }
            moves.add(row);
        }

        int n = parts.size();
        int[][] base = new int[n][n], row = new int[1][n];
        for (int i = 0; i < n; ++i) {
            var seq = moves.get(i);
            for (int j : seq) ++base[i][j];
            for (int j = 1; j < seq.size(); ++j) {
                String left = parts.get(seq.get(j - 1));
                int right = seq.get(j);
                for (int k = 0; k < n; ++k) {
                    if (parts.get(right).charAt(0) == left.charAt(left.length() - 1))
                        throw new IllegalStateException("Unstable cut");
                    right = moves.get(right).get(0);
                }
            }
        }
        row[0][0] = 1;
        for (long e = 1000000000000L - 1; e > 0; e >>= 1) {
            if ((e & 1) != 0) row = multiply(row, base);
            if (e > 1) base = multiply(base, base);
        }
        int[] answer = new int[3];
        for (int i = 0; i < n; ++i) {
            for (char digit : parts.get(i).toCharArray())
                answer[digit - '1'] += row[0][i];
        }
        System.out.println((answer[0] & MASK) + "," + (answer[1] & MASK) + "," + (answer[2] & MASK));
    }
}
