#include <array>
#include <fstream>
#include <iostream>
#include <regex>
#include <stdexcept>
#include <string>
#include <vector>
using namespace std;

struct Run {
    int a, b;
    vector<int> cells;
    vector<array<int, 3>> options;

    void prepare() {
        for (int mask = 2; mask < 1024; mask += 2) {
            if (__builtin_popcount(mask) != (int)cells.size()) continue;
            int sum = 0;
            for (int d = 1; d <= 9; d++)
                if ((mask & (1 << d)) != 0) sum += d;
            int h = sum / 10, l = sum % 10;
            if ((a == 10) == (h == 0) && (a == b) == (h == l))
                options.push_back({mask, 1 << h, 1 << l});
        }
    }
};

static bool unique(vector<int>& m, const vector<int>& cells) {
    int used = 0;
    for (int i : cells) {
        if (m[i] == 0) return false;
        if (__builtin_popcount(m[i]) == 1) {
            if ((used & m[i]) != 0) return false;
            used |= m[i];
        }
    }
    for (int i : cells)
        if (__builtin_popcount(m[i]) > 1) m[i] &= ~used;
    return true;
}

static long long search(vector<int> m, const vector<Run>& runs) {
    while (true) {
        auto before = m;
        if (!unique(m, {0,1,2,3,4,5,6,7,8,9})) return -1;
        for (const Run& r : runs) {
            if (!unique(m, r.cells)) return -1;
            int high = 0, low = 0, digits = 0;
            for (const auto& opt : r.options) {
                if ((m[r.a] & opt[1]) == 0 || (m[r.b] & opt[2]) == 0) continue;
                bool ok = true;
                for (int i : r.cells)
                    if ((m[i] & opt[0]) == 0) ok = false;
                if (ok) {
                    digits |= opt[0];
                    high |= opt[1];
                    low |= opt[2];
                }
            }
            if (digits == 0) return -1;
            m[r.a] &= high;
            m[r.b] &= low;
            for (int i : r.cells) m[i] &= digits;
        }
        if (m == before) break;
    }
    int best = -1;
    for (int i = 0; i < (int)m.size(); i++)
        if (__builtin_popcount(m[i]) != 1 &&
            (best < 0 || __builtin_popcount(m[i]) < __builtin_popcount(m[best]))) best = i;
    if (best < 0) {
        long long value = 0;
        for (int j = 0; j < 10; j++) value = value * 10 + __builtin_ctz(m[j]);
        return value;
    }
    for (int x = m[best]; x != 0; x &= x - 1) {
        auto next = m;
        next[best] = x & -x;
        long long result = search(next, runs);
        if (result >= 0) return result;
    }
    return -1;
}

static long long solve(const string& line) {
    int width = line[0] - '0';
    vector<string> grid;
    regex cells("\\([^)]+\\)|[A-Z]");
    for (sregex_iterator it(line.begin(), line.end(), cells); it != sregex_iterator(); ++it)
        grid.push_back(it->str());
    vector<int> id(grid.size(), -1);
    int size = 11;
    for (int i = 0; i < (int)grid.size(); i++) {
        char c = grid[i][0];
        if (c == 'O') id[i] = size++;
        if (c >= 'A' && c <= 'J') id[i] = c - 'A';
    }
    vector<int> m(size, 1023);
    m[10] = 1; // Implicit tens digit of a single-letter sum.
    for (int i : id) if (i >= 0) m[i] &= 1022;
    vector<Run> runs;
    regex clue("[hv][A-J]+");
    for (int i = 0; i < (int)grid.size(); i++) {
        for (sregex_iterator it(grid[i].begin(), grid[i].end(), clue); it != sregex_iterator(); ++it) {
            string s = it->str();
            Run r;
            r.a = s.length() == 2 ? 10 : s[1] - 'A';
            r.b = s.back() - 'A';
            int step = s[0] == 'h' ? 1 : width;
            for (int j = i + step; j < (int)id.size() && id[j] >= 0; j += step)
                r.cells.push_back(id[j]);
            r.prepare();
            runs.push_back(r);
        }
    }
    return search(m, runs);
}

int main() {
    ifstream input("0424_kakuro200.txt");
    if (!input) throw runtime_error("Missing puzzle file");
    long long sum = 0;
    string line;
    while (getline(input, line)) {
        long long value = solve(line);
        if (value < 0) throw runtime_error(line);
        sum += value;
    }
    cout << sum << '\n';
}
