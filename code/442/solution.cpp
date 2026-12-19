#include <algorithm>
#include <array>
#include <climits>
#include <iostream>
#include <string>
#include <vector>

using namespace std;

bool endsWith(const string& s, const string& t) {
    return s.size() >= t.size() && s.compare(s.size() - t.size(), t.size(), t) == 0;
}

int main() {
    long long rank = 1000000000000000000LL + 1; // Include zero.
    int length = 19;
    vector<string> words;
    vector<string> states;
    states.push_back("");
    for (long long p = 11; ; p *= 11) {
        string s = to_string(p);
        words.push_back(s);
        for (size_t i = 1; i < s.length(); i++) {
            string prefix = s.substr(0, i);
            if (find(states.begin(), states.end(), prefix) == states.end()) states.push_back(prefix);
        }
        if (p > LLONG_MAX / 11) break;
    }

    int size = states.size();
    vector<array<int, 10>> next(size);
    for (int i = 0; i < size; i++) {
        for (int d = 0; d < 10; d++) {
            string s = states[i] + to_string(d);
            int best = 0;
            for (int k = 1; k < size; k++)
                if (states[k].length() > states[best].length() &&
                    endsWith(s, states[k])) best = k;
            for (const string& word : words)
                if (endsWith(s, word)) best = -1;
            next[i][d] = best;
        }
    }

    vector<vector<long long>> ways(length + 1, vector<long long>(size));
    for (int i = 0; i < size; i++) ways[0][i] = 1;
    for (int len = 1; len <= length; len++) {
        for (int i = 0; i < size; i++) {
            for (int dest : next[i])
                if (dest >= 0) ways[len][i] = min(rank, ways[len][i] + ways[len-1][dest]);
        }
    }

    int state = 0;
    long long answer = 0;
    for (int left = length - 1; left >= 0; left--) {
        for (int d = 0; d < 10; d++) {
            int dest = next[state][d];
            if (dest < 0) continue;
            if (rank > ways[left][dest]) rank -= ways[left][dest];
            else {
                answer = answer * 10 + d;
                state = dest;
                break;
            }
        }
    }
    cout << answer << '\n';
}
