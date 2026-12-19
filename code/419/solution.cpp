#include <algorithm>
#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

using namespace std;
using Matrix = vector<vector<unsigned>>;
constexpr unsigned mask = (1u << 30) - 1;

string say(const string& s) {
    string out;
    for (size_t i = 0; i < s.size();) {
        size_t j = i + 1;
        while (j < s.size() && s[j] == s[i]) ++j;
        out += to_string(j - i) + s[i];
        i = j;
    }
    return out;
}

bool candidate(char last, string right) {
    for (int i = 0; i < 15; ++i) {
        if (last == right.front()) return false;
        right = say(right);
    }
    return true;
}

Matrix multiply(const Matrix& a, const Matrix& b) {
    int n = b.size();
    Matrix out(a.size(), vector<unsigned>(n));
    for (size_t i = 0; i < a.size(); ++i)
        for (int k = 0; k < n; ++k)
            for (int j = 0; j < n; ++j)
                out[i][j] = (out[i][j] + a[i][k] * b[k][j]) & mask;
    return out;
}

int main() {
    vector<string> parts{"1"};
    vector<vector<int>> moves;
    for (size_t i = 0; i < parts.size(); ++i) {
        string s = say(parts[i]);
        vector<int> row;
        size_t start = 0;
        for (size_t j = 1; j <= s.size(); ++j) {
            if (j < s.size() && !candidate(s[j - 1], s.substr(j))) continue;
            string part = s.substr(start, j - start);
            auto it = find(parts.begin(), parts.end(), part);
            row.push_back(it - parts.begin());
            if (it == parts.end()) parts.push_back(part);
            start = j;
        }
        moves.push_back(row);
    }

    int n = parts.size();
    Matrix base(n, vector<unsigned>(n)), row(1, vector<unsigned>(n));
    for (int i = 0; i < n; ++i) {
        for (int j : moves[i]) ++base[i][j];
        // Certify every cut over the entire orbit of its right-hand block.
        for (size_t j = 1; j < moves[i].size(); ++j) {
            char last = parts[moves[i][j - 1]].back();
            int right = moves[i][j];
            for (int k = 0; k < n; ++k) {
                if (parts[right].front() == last) throw logic_error("Unstable cut");
                right = moves[right][0];
            }
        }
    }
    row[0][0] = 1;
    for (long long e = 1000000000000LL - 1; e; e >>= 1) {
        if (e & 1) row = multiply(row, base);
        if (e > 1) base = multiply(base, base);
    }
    for (char digit = '1'; digit <= '3'; ++digit) {
        unsigned total = 0;
        for (int i = 0; i < n; ++i)
            total += row[0][i] * count(parts[i].begin(), parts[i].end(), digit);
        cout << (total & mask) << (digit == '3' ? '\n' : ',');
    }
}
