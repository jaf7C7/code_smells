import pytest

from quiz import QuizNight


@pytest.fixture
def quiz():
    quiz = QuizNight(entry_fee=2.0, prize_share=0.5)
    quiz.register_team("Quizteama Aguilera", ["Ann", "Bob", "Cat"])
    quiz.register_team("Les Quizerables", ["Dev", "Eve"])
    quiz.register_team("Universally Challenged", ["Fay", "Gus", "Hal", "Ivy"])
    quiz.add_question(1, "Capital of Australia?", "Canberra")
    quiz.add_question(1, "Largest planet?", "Jupiter")
    quiz.add_question(1, "Author of Emma?", "Austen")
    quiz.add_question(2, "Chemical symbol for gold?", "Au")
    quiz.add_question(2, "Year of the Moon landing?", "1969")
    return quiz


def test_team_names_must_be_unique(quiz):
    with pytest.raises(ValueError, match="Team name taken"):
        quiz.register_team("Les Quizerables", ["Jo"])


def test_lists_teams_yet_to_pay(quiz):
    quiz.pay_entry("Les Quizerables")
    assert quiz.unpaid_teams() == ["Quizteama Aguilera", "Universally Challenged"]


def test_prize_pot_is_a_share_of_paid_entry_fees(quiz):
    quiz.pay_entry("Quizteama Aguilera")
    quiz.pay_entry("Les Quizerables")
    assert quiz.prize_pot() == 5.0


def test_round_sheet_numbers_the_questions_without_answers(quiz):
    assert quiz.round_sheet(2) == ["1. Chemical symbol for gold?", "2. Year of the Moon landing?"]


def test_marks_answers_ignoring_case_and_spaces(quiz):
    assert quiz.mark_round("Les Quizerables", 1, [" canberra ", "Saturn", "AUSTEN"]) == 2


def test_joker_doubles_the_round_it_is_played_on(quiz):
    quiz.play_joker("Les Quizerables", 2)
    assert quiz.mark_round("Les Quizerables", 1, ["Canberra", "Jupiter", "Austen"]) == 3
    assert quiz.mark_round("Les Quizerables", 2, ["Au", "1969"]) == 4


def test_a_team_has_only_one_joker(quiz):
    quiz.play_joker("Les Quizerables", 1)
    with pytest.raises(ValueError, match="already played"):
        quiz.play_joker("Les Quizerables", 2)


def test_standings_rank_by_score_then_name(quiz):
    quiz.mark_round("Universally Challenged", 1, ["Canberra", "Jupiter", "Austen"])
    quiz.mark_round("Quizteama Aguilera", 1, ["Canberra", "Mars", "Austen"])
    quiz.mark_round("Les Quizerables", 1, ["Sydney", "Jupiter", "Austen"])
    assert quiz.standings() == [
        ("Universally Challenged", 3),
        ("Les Quizerables", 2),
        ("Quizteama Aguilera", 2),
    ]


def test_scoreboard_shares_a_position_between_tied_teams(quiz):
    quiz.mark_round("Quizteama Aguilera", 1, ["Canberra", "Jupiter", "Austen"])
    quiz.mark_round("Les Quizerables", 1, ["Canberra", "Jupiter", "Austen"])
    quiz.mark_round("Universally Challenged", 1, ["Canberra", "", ""])
    assert quiz.scoreboard() == [
        "1. Les Quizerables (3)",
        "1. Quizteama Aguilera (3)",
        "3. Universally Challenged (1)",
    ]
