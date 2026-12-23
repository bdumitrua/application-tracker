package app_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
	"github.com/bdumitrua/application-tracker-go/internal/files"
)

func resumes(t *testing.T, client *apptest.Client) []any {
	t.Helper()
	return show(t, client, "/dictionaries")["resumes"].([]any)
}

func upload(t *testing.T, client *apptest.Client, path, name, content string) int64 {
	t.Helper()
	var added struct{ ID int64 }
	client.Upload(t, path, name, []byte(content)).Want(t, http.StatusCreated).Into(t, &added)
	return added.ID
}

func wantFilesOnDisk(t *testing.T, instance *apptest.Env, count int) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(instance.Dir, files.Dir))
	if err != nil {
		t.Fatal(err)
	}
	want(t, "files on disk", len(entries), count)
}

func TestRES_1_SaveAddsAVersionOnlyWhenTheContentDiffers(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	client.Post(t, "/resumes", object{"name": "Go"}).Want(t, http.StatusCreated).WantJSON(t, `{"data":{"id":1,"name":"Go","position":0,
		"archived":false,"applications_count":0,"can_delete":true,
		"current_version":{"id":1,"number":1,"created_at":"2026-01-05T12:00:00Z"}}}`)
	file := upload(t, client, "/resumes/1/files", "Резюме.pdf", "%PDF-1.7")
	content := object{"name": "Go", "url": "https://example.com/cv", "text": "Опыт", "note": "Первая", "file_ids": []int64{file}}
	client.Post(t, "/resumes/1/versions", content).Want(t, http.StatusCreated).WantJSON(t, `{"data":{"id":2,"number":2,"name":"Go",
		"url":"https://example.com/cv","text":"Опыт","note":"Первая","files":[{"id":1,"name":"Резюме.pdf","size":8}],
		"created_at":"2026-01-05T12:00:00Z"}}`)
	content["note"] = "Только пометка"
	var same object
	client.Post(t, "/resumes/1/versions", content).Want(t, http.StatusOK).Into(t, &same)
	want(t, "the version after a save without changes", fmt.Sprint(same["number"], same["note"]), "2Первая")
	for key, value := range map[string]string{"url": "https://example.com/other", "text": "Другой опыт"} {
		other := apptest.New(t).SignedIn(t, owner)
		first := object{"name": "Go", "url": "https://example.com/cv", "text": "Опыт", "note": nil, "file_ids": []int64{}}
		other.Post(t, "/resumes", object{"name": "Go"}).Want(t, http.StatusCreated)
		other.Post(t, "/resumes/1/versions", first).Want(t, http.StatusCreated)
		first[key] = value
		other.Post(t, "/resumes/1/versions", first).Want(t, http.StatusCreated)
	}
	content["file_ids"] = []int64{}
	client.Post(t, "/resumes/1/versions", content).Want(t, http.StatusCreated)
	wantIDs(t, client, "/resumes/1/versions", 3, 2, 1)
}

func TestRES_2_FilesOfAVersionAreLimited(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	add(t, client, "/resumes", object{"name": "Go"})
	add(t, client, "/resumes", object{"name": "PHP"})
	foreign := upload(t, client, "/resumes/2/files", "a.txt", "a")
	client.Post(t, "/resumes/1/versions", object{"name": "Go", "file_ids": []int64{foreign}}).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("file_ids.0", "Выбранное значение поля «Файлы» не существует."))
	var own []int64
	for range 6 {
		own = append(own, upload(t, client, "/resumes/1/files", "a.txt", "a"))
	}
	client.Post(t, "/resumes/1/versions", object{"name": "Go", "file_ids": own}).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("file_ids", "Можно прикрепить не больше 5 файлов."))
	client.Post(t, "/resumes/1/versions", object{"name": "Go", "file_ids": own[:5]}).Want(t, http.StatusCreated)
}

func TestRES_3_ApplicationKeepsTheVersionItWasSentWith(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	first, second := add(t, client, "/resumes", object{"name": "Go"}), add(t, client, "/resumes", object{"name": "PHP"})
	company := addCompany(t, client, "Альфа")
	id := addApplication(t, client, company, "Go", object{"resume_ids": []int64{first}})
	for _, resume := range []int64{first, second} {
		client.Post(t, fmt.Sprintf("/resumes/%d/versions", resume), object{"name": fmt.Sprint("Новое ", resume)}).Want(t, http.StatusCreated)
	}
	put(t, client, path(id), application(t, client, company, "Go", object{"resume_ids": []int64{second, first}})).Want(t, http.StatusOK)
	bound := ""
	for _, one := range show(t, client, path(id))["resumes"].([]any) {
		bound += fmt.Sprintf("%v@%v ", one.(object)["id"], one.(object)["version_number"])
	}
	want(t, "bound versions", bound, "1@1 2@2 ")
	client.Post(t, fmt.Sprintf("/resumes/%d/versions", second), object{"name": "Архитектор"}).Want(t, http.StatusCreated)
	wantIDs(t, client, found("applications", "архитектор"), id)
	wantIDs(t, client, fmt.Sprintf("/applications?resume[]=%d", second), id)
	wantIDs(t, client, found("applications", "новое"), id)
}

func TestRES_4_ArchivedResumeIsNotPickedAnew(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	resume, company := add(t, client, "/resumes", object{"name": "Go"}), addCompany(t, client, "Альфа")
	id := addApplication(t, client, company, "Go", object{"resume_ids": []int64{resume}})
	put(t, client, "/resumes/1/archive", object{"archived": true}).Want(t, http.StatusOK)
	want(t, "archived", resumes(t, client)[0].(object)["archived"], true)
	body := application(t, client, company, "Go", object{"resume_ids": []int64{resume}})
	put(t, client, path(id), body).Want(t, http.StatusOK)
	client.Post(t, "/applications", body).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal("resume_ids", "Резюме в архиве"))
	put(t, client, "/resumes/1/archive", object{"archived": false}).Want(t, http.StatusOK)
	client.Post(t, "/applications", body).Want(t, http.StatusCreated)
}

func TestRES_5_OnlyAResumeNobodyPickedIsDeleted(t *testing.T) {
	instance := apptest.New(t)
	client := instance.SignedIn(t, owner)
	used, unused := add(t, client, "/resumes", object{"name": "Go"}), add(t, client, "/resumes", object{"name": "PHP"})
	upload(t, client, fmt.Sprintf("/resumes/%d/files", unused), "a.txt", "a")
	id := addApplication(t, client, addCompany(t, client, "Альфа"), "Go", object{"resume_ids": []int64{used}})
	remove(t, client, path(id))
	client.Do(t, http.MethodDelete, fmt.Sprintf("/resumes/%d", used), nil).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("resume", "Резюме выбрано в откликах — его можно только отправить в архив"))
	wantFilesOnDisk(t, instance, 1)
	remove(t, client, fmt.Sprintf("/resumes/%d", unused))
	wantFilesOnDisk(t, instance, 0)
	want(t, "resumes", len(resumes(t, client)), 1)
}

func TestRES_6_FilesOpenInTheBrowserOnlyWhenSafe(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	add(t, client, "/resumes", object{"name": "Go"})
	for name, test := range map[string]struct{ content, query, contentType, disposition string }{
		"Резюме.pdf": {"%PDF-1.7", "", "application/pdf", "inline; filename*=utf-8''%D0%A0%D0%B5%D0%B7%D1%8E%D0%BC%D0%B5.pdf"},
		"cv.pdf":     {"%PDF-1.7", "?download=1", "application/octet-stream", "attachment; filename=cv.pdf"},
		"a.txt":      {"просто текст", "", "text/plain; charset=utf-8", "inline; filename=a.txt"},
		"a.html":     {"<script>alert(1)</script>", "", "application/octet-stream", "attachment; filename=a.html"},
		"b.txt":      {"<!doctype html><script>", "", "application/octet-stream", "attachment; filename=b.txt"},
		"a.svg":      {"<svg onload='alert(1)'>", "", "application/octet-stream", "attachment; filename=a.svg"},
		"a.zip":      {"PK\x03\x04", "", "application/octet-stream", "attachment; filename=a.zip"},
	} {
		t.Run(name, func(t *testing.T) {
			id := upload(t, client, "/resumes/1/files", name, test.content)
			response := client.Get(t, fmt.Sprintf("/resume-files/%d%s", id, test.query)).Want(t, http.StatusOK)
			want(t, "content", string(response.Body), test.content)
			want(t, "type", response.Header.Get("Content-Type"), test.contentType)
			want(t, "disposition", response.Header.Get("Content-Disposition"), test.disposition)
			want(t, "sniffing", response.Header.Get("X-Content-Type-Options"), "nosniff")
		})
	}
}

func TestRES_7_FileSizeIsLimited(t *testing.T) {
	instance := apptest.New(t)
	client := instance.SignedIn(t, owner)
	add(t, client, "/resumes", object{"name": "Go"})
	client.Upload(t, "/resumes/1/files", "a.bin", make([]byte, files.MaxSize)).Want(t, http.StatusCreated)
	for _, size := range []int{files.MaxSize + 1, files.MaxSize + 2<<20} {
		client.Upload(t, "/resumes/1/files", "a.bin", make([]byte, size)).Want(t, http.StatusUnprocessableEntity).
			WantJSON(t, refusal("file", "Файл больше 20 МБ."))
	}
	client.Post(t, "/resumes/1/files", object{}).Want(t, http.StatusUnprocessableEntity)
	wantFilesOnDisk(t, instance, 1)
}
